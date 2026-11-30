package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"sintet/internal/accountfiles"
	"sintet/internal/identity"
)

func (u *updateManager) downloadResponse(ctx context.Context, app *App, p updatePayload) (*http.Response, error) {
	if p.Channel == "dev" {
		client, _, _ := app.updateAccount()
		if client == nil {
			return nil, errors.New("Войдите через Sintet ID")
		}
		return client.DevUpdateArtifact(ctx, p.Version)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.URL, nil)
	if err != nil {
		return nil, err
	}
	return u.client.Do(req)
}

func devLauncherRoot() string {
	return filepath.Join(documentsFolder(), "Sintet DEV")
}

func devLauncherPath() string {
	return filepath.Join(devLauncherRoot(), "Sintet-launcher.exe")
}

func (u *updateManager) checkDev(offer identity.LauncherUpdateOffer) updateView {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.payload = updatePayload{}
	u.state = updateView{CurrentVersion: launcherVersion, Channel: "dev", Tester: offer.Tester && launcherChannel != "dev"}
	if !offer.Tester {
		return u.state
	}
	current := launcherVersion
	if launcherChannel != "dev" {
		if _, err := os.Stat(devLauncherPath()); err == nil {
			u.state.DevInstalled = true
			if version, err := os.ReadFile(filepath.Join(devLauncherRoot(), "installed-version")); err == nil {
				current = string(version)
			}
		}
	}
	payload, err := parseSignedUpdate(offer.DevRelease)
	if err == nil && payload.Channel == "dev" {
		u.payload = payload
		u.state.LatestVersion, u.state.LatestLabel = payload.Version, payload.displayLabel()
		u.state.Notes = append([]string(nil), payload.Notes...)
		u.state.Available = versionIsNewer(payload.Version, current)
	}
	return u.state
}

func (a *App) verifyDevOffer(payload updatePayload) error {
	client, root, key := a.updateAccount()
	selected := func() bool { return launcherChannel == "dev" || selectedUpdateChannel(root, key) == "dev" }
	if client == nil || !selected() {
		return errors.New("Выберите канал DEV в настройках обновлений")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	offer, err := client.DevUpdateOffer(ctx)
	if err != nil {
		return err
	}
	current, err := parseSignedUpdate(offer.DevRelease)
	active, _, _ := a.updateAccount()
	if err != nil || !offer.Tester || active != client || !selected() || current.Channel != "dev" || current.Version != payload.Version || current.SHA256 != payload.SHA256 {
		return errors.New("Обновление DEV не назначено текущему аккаунту")
	}
	return nil
}

func (a *App) OpenDevLauncher() error {
	client, root, key := a.updateAccount()
	if launcherChannel == "dev" || client == nil || selectedUpdateChannel(root, key) != "dev" {
		return errors.New("Выберите канал DEV в настройках обновлений")
	}
	return startDevLauncher()
}

func startDevLauncher() error {
	cmd := exec.Command(devLauncherPath())
	cmd.Dir = devLauncherRoot()
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

func (u *updateManager) installDevCopy(payload updatePayload, source string) {
	if err := os.MkdirAll(devLauncherRoot(), 0700); err != nil {
		u.fail(err)
		return
	}
	staged := filepath.Join(devLauncherRoot(), "Sintet-launcher-"+payload.Version+".part")
	if err := copyFile(source, staged); err != nil {
		u.fail(err)
		return
	}
	defer os.Remove(staged)
	if err := os.Rename(staged, devLauncherPath()); err != nil {
		u.fail(errors.New("Закройте лаунчер DEV и повторите обновление"))
		return
	}
	if err := accountfiles.Write(filepath.Join(devLauncherRoot(), "installed-version"), []byte(payload.Version)); err != nil {
		u.fail(err)
		return
	}
	u.mu.Lock()
	u.state.Available, u.state.DevInstalled, u.state.Downloading = false, true, false
	u.state.Stage = ""
	u.mu.Unlock()
	if err := startDevLauncher(); err != nil {
		u.fail(err)
	}
}
