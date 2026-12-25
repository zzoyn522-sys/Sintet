package main

import (
	"context"
	"errors"
	"io"
	"net/http"
	"time"
)

const betaRollbackManifestURL = "https://sintet-updates.zzoyn522.workers.dev/beta/rollback.json"

var errBetaRollbackUnavailable = errors.New("Откат BETA сейчас недоступен")

type betaRollbackView struct {
	Version string `json:"version"`
	Label   string `json:"label"`
	SHA256  string `json:"sha256"`
}

type betaRollbackSelection struct {
	payload updatePayload
	root    string
	key     string
}

func validBetaRollbackCandidate(p updatePayload, current, running, selected string) bool {
	return running == "beta" && selected == "beta" && p.Beta && !p.PublicBeta && p.Channel == "" &&
		p.URL != "" && validUpdatePayload(p) && versionIsNewer(current, p.Version)
}

func sameBetaRollback(a, b updatePayload) bool {
	return a.Beta && b.Beta && !a.PublicBeta && !b.PublicBeta && a.Channel == "" && b.Channel == "" &&
		a.Version == b.Version && a.DisplayVersion == b.DisplayVersion && a.ReleaseVersion == b.ReleaseVersion &&
		a.URL == b.URL && a.SHA256 == b.SHA256 && a.Size == b.Size
}

func fetchBetaRollbackSigned(ctx context.Context, endpoint, ua string) (updatePayload, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return updatePayload{}, err
	}
	req.Header.Set("Cache-Control", "no-cache, no-store")
	if ua != "" {
		req.Header.Set("User-Agent", ua)
	}
	client := &http.Client{Timeout: 12 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	response, err := client.Do(req)
	if err != nil {
		return updatePayload{}, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return updatePayload{}, errBetaRollbackUnavailable
	}
	raw, err := io.ReadAll(io.LimitReader(response.Body, 64*1024+1))
	if err != nil || len(raw) > 64*1024 {
		return updatePayload{}, errBetaRollbackUnavailable
	}
	p, err := parseSignedUpdate(raw)
	if err != nil || !p.Beta || p.PublicBeta || p.Channel != "" {
		return updatePayload{}, errBetaRollbackUnavailable
	}
	return p, nil
}

// A signed download alone is insufficient: the archive must still list it,
// and its shipped native prelaunch updater must not immediately replace it.
func authorizedBetaRollback(ctx context.Context, current, running, selected string) (updatePayload, error) {
	if running != "beta" || selected != "beta" {
		return updatePayload{}, errBetaRollbackUnavailable
	}
	p, err := fetchBetaRollbackSigned(ctx, betaRollbackManifestURL, "")
	if err != nil || !validBetaRollbackCandidate(p, current, running, selected) {
		return updatePayload{}, errBetaRollbackUnavailable
	}
	pinned, err := fetchBetaRollbackSigned(ctx, betaManifestURL, "Sintet-Updater/"+p.Version)
	if err != nil || !sameBetaRollback(p, pinned) {
		return updatePayload{}, errBetaRollbackUnavailable
	}
	return p, nil
}

func (a *App) BetaRollbackOffer() (betaRollbackView, error) {
	if a.updates == nil {
		return betaRollbackView{}, errBetaRollbackUnavailable
	}
	_, root, key := a.updateAccount()
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	p, err := authorizedBetaRollback(ctx, launcherVersion, runningUpdateChannel(), selectedUpdateChannel(root, key))
	_, activeRoot, activeKey := a.updateAccount()
	if err != nil || root != activeRoot || key != activeKey || selectedUpdateChannel(root, key) != "beta" {
		return betaRollbackView{}, errBetaRollbackUnavailable
	}
	return betaRollbackView{Version: p.Version, Label: p.displayLabel(), SHA256: p.SHA256}, nil
}

func (a *App) QueueBetaRollback(version, hash string) error {
	u := a.updates
	if u == nil {
		return errBetaRollbackUnavailable
	}
	u.selectionMu.Lock()
	defer u.selectionMu.Unlock()
	_, root, key := a.updateAccount()
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	p, err := authorizedBetaRollback(ctx, launcherVersion, runningUpdateChannel(), selectedUpdateChannel(root, key))
	_, aktyRoot, aktyKey := a.updateAccount()
	if err != nil || p.Version != version || p.SHA256 != hash || root != aktyRoot || key != aktyKey || selectedUpdateChannel(root, key) != "beta" {
		return errBetaRollbackUnavailable
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.state.Checking || u.state.Downloading || u.rollback != nil {
		return errBetaRollbackUnavailable
	}
	u.rollback = &betaRollbackSelection{payload: p, root: root, key: key}
	u.state.Channel = "beta"
	u.state.LatestVersion = p.Version
	u.state.LatestLabel = p.displayLabel()
	u.state.Rollback = true
	u.state.Available = true
	u.state.CanReturn = false
	u.state.Error = ""
	return nil
}

func (u *updateManager) clearBetaRollbackLocked() {
	if u.rollback != nil && !u.state.Downloading {
		u.rollback = nil
		u.state.Rollback = false
		u.state.Available = false
		u.state.LatestVersion = ""
		u.state.LatestLabel = ""
	}
}

func (a *App) CancelBetaRollback() {
	if u := a.updates; u != nil {
		u.selectionMu.Lock()
		defer u.selectionMu.Unlock()
		u.mu.Lock()
		defer u.mu.Unlock()
		u.clearBetaRollbackLocked()
	}
}

func (u *updateManager) pendingBetaRollback(root, key, selected string) bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.rollback != nil && (u.rollback.root != root || u.rollback.key != key || selected != "beta") {
		u.clearBetaRollbackLocked()
	}
	return u.rollback != nil
}

func (a *App) installConfirmedBetaRollback() error {
	u := a.updates
	u.selectionMu.Lock()
	defer u.selectionMu.Unlock()
	u.mu.RLock()
	selected := u.rollback
	busy := u.state.Checking || u.state.Downloading
	u.mu.RUnlock()
	if selected == nil || busy {
		return errBetaRollbackUnavailable
	}
	verify := func() error {
		_, root, key := a.updateAccount()
		if root != selected.root || key != selected.key || selectedUpdateChannel(root, key) != "beta" {
			return errBetaRollbackUnavailable
		}
		ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
		defer cancel()
		p, err := authorizedBetaRollback(ctx, launcherVersion, runningUpdateChannel(), "beta")
		_, activeRoot, activeKey := a.updateAccount()
		if err != nil || !sameBetaRollback(p, selected.payload) || root != activeRoot || key != activeKey || selectedUpdateChannel(root, key) != "beta" {
			return errBetaRollbackUnavailable
		}
		return nil
	}
	if err := verify(); err != nil {
		u.mu.Lock()
		u.clearBetaRollbackLocked()
		u.mu.Unlock()
		return err
	}
	u.mu.Lock()
	if u.rollback != selected || u.state.Checking || u.state.Downloading {
		u.mu.Unlock()
		return errBetaRollbackUnavailable
	}
	u.state.Downloading = true
	u.state.Stage = "Подготовка обновления"
	u.state.Error = ""
	u.state.Percent = 0
	u.state.Downloaded = 0
	u.state.Total = selected.payload.Size
	u.mu.Unlock()
	go u.downloadAndApply(a, selected.payload, verify)
	return nil
}

func downloadBetaRollbackArtifact(ctx context.Context, p updatePayload) (*http.Response, error) {
	if !p.Beta || p.PublicBeta || p.Channel != "" || !validUpdatePayload(p) {
		return nil, errBetaRollbackUnavailable
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.URL, nil)
	if err != nil {
		return nil, err
	}
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	return client.Do(req)
}

func (u *updateManager) rejectBetaRollback(err error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.state.Downloading = false
	u.state.Stage = ""
	u.state.Error = err.Error()
	u.clearBetaRollbackLocked()
}
