package main

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sintet/internal/identity"
	"sintet/internal/linuxupdate"
	"sintet/internal/releaseversion"
	"strconv"
	"strings"
	"sync"
	"time"
)

// VERSION records the public release version.
//
//go:embed VERSION
var defaultLauncherVersion string

// Release builds can override the version with a linker flag.
var launcherVersion string
var launcherPublicVersion string
var launcherDisplayVersion string
var updatePublicKeyHex = "6465d83b4eece79f1bae8ef11c302271f9c79683c4b3cf38f5a2e5c8fa5ae99f"

const devUpdatePublicKeyHex = "c8597e91a90a5e7dac8222654f5a7515a5f524068383717889e175079ab58126"

var updateHealthMarker string
var targetedBootstrapAccountID string
var launcherChannel string

func init() {
	if launcherVersion == "" {
		launcherDisplayVersion = strings.TrimSpace(defaultLauncherVersion)
		launcherVersion, _ = releaseversion.Build(launcherDisplayVersion, "")
	}
}

const updateManifestURL = "https://sintet-updates.zzoyn522.workers.dev/stable/latest.json"

var errUpdateFeedMissing = errors.New("В этом канале пока нет обновлений")

const betaManifestURL = "https://sintet-updates.zzoyn522.workers.dev/beta/latest.json"
const officialManifestURL = "https://sintet-updates.zzoyn522.workers.dev/stable/official.json"

type signedUpdateEnvelope struct {
	Payload   string `json:"payload"`
	Signature string `json:"signature"`
}

type updatePayload struct {
	Version        string   `json:"version"`
	DisplayVersion string   `json:"displayVersion,omitempty"`
	ReleaseVersion string   `json:"releaseVersion,omitempty"`
	Channel        string   `json:"channel,omitempty"`
	Beta           bool     `json:"beta,omitempty"`
	PublicBeta     bool     `json:"publicBeta,omitempty"`
	Notes          []string `json:"notes,omitempty"`
	URL            string   `json:"url"`
	SHA256         string   `json:"sha256"`
	Size           int64    `json:"size"`
	Released       string   `json:"releasedAt,omitempty"`
}

type updateView struct {
	CurrentVersion string   `json:"currentVersion"`
	LatestVersion  string   `json:"latestVersion,omitempty"`
	LatestLabel    string   `json:"latestLabel,omitempty"`
	Notes          []string `json:"notes,omitempty"`
	Available      bool     `json:"available"`
	Checking       bool     `json:"checking"`
	Downloading    bool     `json:"downloading"`
	Percent        float64  `json:"percent"`
	Downloaded     int64    `json:"downloaded"`
	Total          int64    `json:"total"`
	Stage          string   `json:"stage,omitempty"`
	Error          string   `json:"error,omitempty"`
	Tester         bool     `json:"tester"`
	OfficialOnly   bool     `json:"officialOnly"`
	CanReturn      bool     `json:"canReturn"`
	Rollback       bool     `json:"rollback"`
	Channel        string   `json:"channel,omitempty"`
	DevInstalled   bool     `json:"devInstalled"`
	LinuxManaged   bool     `json:"linuxManaged,omitempty"`
	LinuxRollback  bool     `json:"linuxRollback,omitempty"`
	LinuxStatus    string   `json:"linuxStatus,omitempty"`
}

type updateManager struct {
	selectionMu    sync.Mutex
	rollback       *betaRollbackSelection
	mu             sync.RWMutex
	state          updateView
	payload        updatePayload
	linuxPayload   linuxupdate.Release
	linuxSelection linuxUpdateSelection
	client         *http.Client
	root           string
}

type linuxUpdateSelection struct {
	account            *identity.Client
	root, key, channel string
}

func newUpdateManager(root string) *updateManager {
	return &updateManager{root: root, client: &http.Client{}, state: updateView{CurrentVersion: launcherVersion, Channel: runningUpdateChannel()}}
}

func (a *App) CheckForUpdates() updateView {
	if runtime.GOOS == "linux" {
		return a.checkLinuxUpdates()
	}
	if a.updates == nil {
		return updateView{CurrentVersion: launcherVersion, Error: "Проверка обновлений недоступна"}
	}
	client, root, key := a.updateAccount()
	channel := selectedUpdateChannel(root, key)
	if launcherChannel == "dev" {
		channel = "dev"
	}
	if a.updates.pendingBetaRollback(root, key, channel) {
		return a.updates.view()
	}
	result := a.updates.check(contextWithoutCancel(), client, channel)
	active, activeRoot, activeKey := a.updateAccount()
	if active != client || activeRoot != root || activeKey != key || launcherChannel != "dev" && selectedUpdateChannel(root, key) != channel {
		result.Tester, result.CanReturn, result.Available = false, false, false
		a.updates.clearStaleSelection(channel)
	}
	return result
}

func (a *App) activeUpdateClient() *identity.Client {
	client, _, _ := a.updateAccount()
	return client
}

func (a *App) LauncherVersion() string { return launcherVersion }
func (a *App) LauncherDisplayVersion() string {
	return currentReleaseLabel()
}

type launcherBuildInfo struct {
	Label   string `json:"label"`
	Build   string `json:"build"`
	Channel string `json:"channel"`
}

func (a *App) LauncherBuildInfo() launcherBuildInfo {
	if runtime.GOOS == "linux" {
		return launcherBuildInfo{Label: currentReleaseLabel(), Build: linuxPackageVersion(), Channel: linuxupdate.VersionChannel(linuxPackageVersion())}
	}
	release := currentRelease()
	channel := release.releaseChannel()
	if channel == "" {
		channel = "stable"
	}
	return launcherBuildInfo{Label: currentReleaseLabel(), Build: release.Version, Channel: channel}
}

func currentRelease() updatePayload {
	return updatePayload{Version: launcherVersion, DisplayVersion: launcherDisplayVersion, ReleaseVersion: launcherPublicVersion, Channel: launcherChannel}
}
func currentReleaseLabel() string {
	if runtime.GOOS == "linux" {
		return linuxReleaseDisplayLabel()
	}
	return currentRelease().displayLabel()
}
func currentReleaseNumber() string {
	return currentRelease().releaseNumber()
}

func (p updatePayload) releaseChannel() string {
	if p.Beta {
		return "beta"
	}
	return p.Channel
}

func (p updatePayload) releaseNumber() string {
	if p.ReleaseVersion != "" && releaseversion.BetaRevision(p.ReleaseVersion, p.DisplayVersion, p.Version, p.releaseChannel()) {
		return p.ReleaseVersion
	}
	if version := releaseversion.Display(p.DisplayVersion, p.Version, p.releaseChannel()); version != "" {
		return version
	}
	return p.Version
}

func (p updatePayload) displayLabel() string {
	return releaseVersionLabel(p.releaseNumber(), p.releaseChannel())
}

func releaseVersionLabel(version, channel string) string {
	if channel == "beta" {
		return version + " BETA"
	}
	if channel == "dev" {
		return version + " DEV"
	}
	if channel == "test" {
		parts := strings.Split(version, ".")
		if len(parts) > 3 {
			version = strings.Join(parts[:3], ".")
		}
		return version + " TEST"
	}
	return version
}

func (a *App) UpdateState() updateView {
	if runtime.GOOS == "linux" {
		return a.linuxUpdateState()
	}
	if a.updates == nil {
		return updateView{CurrentVersion: launcherVersion}
	}
	return a.updates.view()
}

func installableUpdateChannel(p updatePayload) string {
	if channel := p.releaseChannel(); channel != "" {
		return channel
	}
	return "stable"
}

func canReturnToStable(payload updatePayload, current, activeChannel, selected string) bool {
	return selected == "stable" && (activeChannel == "beta" || activeChannel == "test") &&
		payload.URL != "" && installableUpdateChannel(payload) == "stable" && versionIsNewer(current, payload.Version)
}

func (a *App) InstallUpdate() error {
	if runtime.GOOS == "linux" {
		return a.installLinuxUpdate()
	}
	if a.updates == nil {
		return errors.New("Обновления недоступны")
	}
	a.updates.mu.RLock()
	payload, checked := a.updates.payload, a.updates.state.Channel
	rollback := a.updates.rollback != nil
	a.updates.mu.RUnlock()
	if rollback {
		return a.installConfirmedBetaRollback()
	}
	client, root, key := a.updateAccount()
	selected := selectedUpdateChannel(root, key)
	if launcherChannel == "dev" {
		selected = "dev"
	}
	if selected != checked || installableUpdateChannel(payload) != selected {
		return errors.New("Канал изменился. Проверьте обновления заново")
	}
	if selected == "dev" {
		if err := a.verifyDevOffer(payload); err != nil {
			return err
		}
	}
	if selected == "test" {
		if client == nil {
			return errors.New("Для обновления TEST нужен Sintet ID")
		}
		ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
		offer, err := client.UpdateOfferDetails(ctx)
		cancel()
		if err != nil {
			return err
		}
		current, err := parseSignedUpdate(offer.Release)
		active, activeRoot, activeKey := a.updateAccount()
		if err != nil || !offer.Tester || active != client || activeRoot != root || activeKey != key ||
			selectedUpdateChannel(root, key) != "test" || current.releaseChannel() != "test" || current.Version != payload.Version || current.SHA256 != payload.SHA256 {
			a.updates.clearStaleSelection(checked)
			return errors.New("TEST-обновление не разрешено для текущего аккаунта")
		}
	}
	return a.updates.install(a, payload, false)
}

func (a *App) ReturnToOfficialVersion() error {
	if runtime.GOOS == "linux" {
		return a.returnLinuxToOfficial()
	}
	if a.updates == nil {
		return errors.New("Нет доступного обновления")
	}
	client, root, key := a.updateAccount()
	if selectedUpdateChannel(root, key) != "stable" {
		return errors.New("Сначала выберите стабильный канал")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	payload, err := fetchPublicChannel(ctx, "stable")
	if err != nil {
		return err
	}
	current, activeRoot, activeKey := a.updateAccount()
	if current != client || activeRoot != root || activeKey != key ||
		!canReturnToStable(payload, launcherVersion, runningUpdateChannel(), selectedUpdateChannel(root, key)) {
		return errors.New("Возврат на стабильную версию недоступен")
	}
	return a.updates.install(a, payload, true)
}

func (u *updateManager) clearStaleSelection(channel string) {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.state.Channel == channel && !u.state.Checking && !u.state.Downloading {
		u.payload = updatePayload{}
		u.state.Available, u.state.CanReturn = false, false
	}
}

func (u *updateManager) view() updateView {
	u.mu.RLock()
	defer u.mu.RUnlock()
	v := u.state
	v.Notes = append([]string(nil), v.Notes...)
	return v
}

func (u *updateManager) check(ctx context.Context, account *identity.Client, channel string) updateView {
	u.mu.Lock()
	if u.state.Checking || u.state.Downloading {
		v := u.state
		u.mu.Unlock()
		return v
	}
	u.state = updateView{CurrentVersion: launcherVersion, Checking: true, Channel: channel}
	u.mu.Unlock()

	checkCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	var offer identity.LauncherUpdateOffer
	if account != nil {
		offerCtx, stop := context.WithTimeout(checkCtx, 7*time.Second)
		if channel == "dev" {
			offer, _ = account.DevUpdateOffer(offerCtx)
		} else {
			offer, _ = account.UpdateOfferDetails(offerCtx)
		}
		stop()
	}
	if channel == "dev" {
		return u.checkDev(offer)
	}
	var payload updatePayload
	var err error
	switch channel {
	case "stable", "beta":
		payload, err = fetchPublicChannel(checkCtx, channel)
	case "test":
		if !offer.Tester {
			err = errors.New("Для канала TEST нужен бейдж тестировщика Sintet ID")
		} else if len(offer.Release) != 0 && string(offer.Release) != "null" {
			payload, err = parseSignedUpdate(offer.Release)
			if err == nil && payload.releaseChannel() != "test" {
				err = errors.New("Манифест не соответствует каналу TEST")
			}
		}
	default:
		err = errors.New("Недопустимый канал обновлений")
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	u.payload = updatePayload{}
	u.state = updateView{CurrentVersion: launcherVersion, Tester: offer.Tester, OfficialOnly: channel == "stable", Channel: channel}
	if err != nil {
		u.state.Error = err.Error()
		return u.state
	}
	u.payload = payload
	u.state.LatestVersion, u.state.Notes = payload.Version, append([]string(nil), payload.Notes...)
	if payload.Version != "" {
		u.state.LatestLabel = payload.displayLabel()
	}
	u.state.Available = payload.URL != "" && versionIsNewer(payload.Version, launcherVersion)
	u.state.CanReturn = canReturnToStable(payload, launcherVersion, runningUpdateChannel(), channel)
	return u.state
}

func fetchPublicChannel(ctx context.Context, channel string) (updatePayload, error) {
	switch channel {
	case "stable":
		public, err := fetchUpdateManifest(ctx, updateManifestURL, "stable")
		if err != nil {
			public, err = fetchUpdateManifest(ctx, officialManifestURL, "stable")
		}
		return public, err
	case "beta":
		payload, err := fetchUpdateManifest(ctx, betaManifestURL, "beta")
		if errors.Is(err, errUpdateFeedMissing) {
			return updatePayload{}, nil
		}
		return payload, err
	default:
		return updatePayload{}, errors.New("Недопустимый публичный канал")
	}
}

func fetchUpdateManifest(ctx context.Context, address, channel string) (updatePayload, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return updatePayload{}, err
	}
	checkClient := &http.Client{Timeout: 18 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := checkClient.Do(req)
	if err != nil {
		return updatePayload{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return updatePayload{}, errUpdateFeedMissing
	}
	if resp.StatusCode != http.StatusOK {
		return updatePayload{}, fmt.Errorf("сервер обновлений ответил %s", resp.Status)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 64*1024+1))
	if err != nil || len(data) > 64*1024 {
		return updatePayload{}, errors.New("не удалось прочитать манифест обновлений")
	}
	payload, err := parseSignedUpdate(data)
	if err == nil && (payload.Channel != "" || installableUpdateChannel(payload) != channel) {
		return updatePayload{}, errors.New("Недопустимый канал общего манифеста")
	}
	return payload, err
}

func parseSignedUpdate(data []byte) (updatePayload, error) {
	var envelope signedUpdateEnvelope
	if len(data) > 64*1024 || json.Unmarshal(data, &envelope) != nil {
		return updatePayload{}, errors.New("манифест обновлений повреждён")
	}
	payloadBytes, err := base64.StdEncoding.DecodeString(envelope.Payload)
	if err != nil {
		return updatePayload{}, errors.New("подпись манифеста некорректна")
	}
	var decoded updatePayload
	if err = json.Unmarshal(payloadBytes, &decoded); err != nil {
		return updatePayload{}, errors.New("содержимое манифеста некорректно")
	}
	key := updatePublicKeyHex
	if decoded.Channel == "dev" {
		key = devUpdatePublicKeyHex
	}
	pub, err := hex.DecodeString(key)
	if err != nil || len(pub) != ed25519.PublicKeySize {
		return updatePayload{}, errors.New("проверка обновлений не настроена в этой сборке")
	}
	sig, err := base64.StdEncoding.DecodeString(envelope.Signature)
	if err != nil || !ed25519.Verify(ed25519.PublicKey(pub), payloadBytes, sig) {
		return updatePayload{}, errors.New("подпись манифеста не прошла проверку")
	}
	if decoded.ReleaseVersion != "" && (!decoded.Beta || decoded.PublicBeta || decoded.Channel != "") {
		return updatePayload{}, errors.New("invalid BETA release revision")
	}
	payload := decoded
	payload.Beta = payload.Beta || payload.PublicBeta
	if !validUpdatePayload(payload) {
		return updatePayload{}, errors.New("манифест содержит недопустимые параметры")
	}
	return payload, nil
}

func contextWithoutCancel() context.Context { return context.Background() }

func validUpdatePayload(p updatePayload) bool {
	if !releaseversion.BetaRevision(p.ReleaseVersion, p.DisplayVersion, p.Version, p.releaseChannel()) {
		return false
	}
	if p.Channel != "" && (p.Channel != "test" && p.Channel != "dev" || p.Beta) {
		return false
	}
	if p.Channel == "dev" || strings.HasPrefix(p.Version, "2.") {
		expected, err := releaseversion.Build(p.DisplayVersion, p.releaseChannel())
		if err != nil || expected != p.Version {
			return false
		}
	}
	if !versionIsNewer(p.Version, "0.0.0") || p.Size < 1 || p.Size > 350*1024*1024 || len(p.SHA256) != 64 {
		return false
	}
	if _, err := hex.DecodeString(p.SHA256); err != nil {
		return false
	}
	parsed, err := http.NewRequest(http.MethodGet, p.URL, nil)
	if err != nil || parsed.URL.Scheme != "https" || parsed.URL.RawQuery != "" || parsed.URL.User != nil || parsed.URL.Fragment != "" {
		return false
	}
	if p.Channel == "dev" {
		return p.URL == publicIdentityService+"/api/launcher/update/dev/"+p.Version
	}
	return parsed.URL.Host == "sintet-updates.zzoyn522.workers.dev" && parsed.URL.Path == "/stable/Sintet-"+p.Version+".exe"
}

func versionIsNewer(candidate, current string) bool {
	parse := func(s string) ([]int, bool) {
		parts := strings.Split(strings.TrimPrefix(strings.TrimSpace(s), "v"), ".")
		if len(parts) < 2 || len(parts) > 4 {
			return nil, false
		}
		out := make([]int, 4)
		for i, part := range parts {
			n, err := strconv.Atoi(part)
			if err != nil || n < 0 {
				return nil, false
			}
			out[i] = n
		}
		return out, true
	}
	a, okA := parse(candidate)
	b, okB := parse(current)
	if !okA || !okB {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return a[i] > b[i]
		}
	}
	return false
}

func (u *updateManager) install(app *App, payload updatePayload, returning bool) error {
	u.selectionMu.Lock()
	defer u.selectionMu.Unlock()
	_, root, key := app.updateAccount()
	selected := selectedUpdateChannel(root, key)
	if launcherChannel == "dev" {
		selected = "dev"
	}
	if installableUpdateChannel(payload) != selected || (returning && !canReturnToStable(payload, launcherVersion, runningUpdateChannel(), selected)) {
		return errors.New("Канал изменился. Проверьте обновления заново")
	}
	u.mu.Lock()
	if u.state.Checking || u.state.Downloading || (!returning && (!u.state.Available || u.payload.Version != payload.Version || u.payload.SHA256 != payload.SHA256)) {
		u.mu.Unlock()
		return errors.New("Нет доступного обновления")
	}
	u.state.LatestVersion = payload.Version
	u.state.LatestLabel = payload.displayLabel()
	u.state.Downloading = true
	u.state.Stage = "Подготовка обновления"
	u.state.Percent = 0
	u.state.Error = ""
	u.mu.Unlock()
	go u.downloadAndApply(app, payload, nil)
	return nil
}

func (u *updateManager) setProgress(stage string, percent float64, downloaded, total int64) {
	u.mu.Lock()
	u.state.Stage = stage
	u.state.Percent = percent
	u.state.Downloaded = downloaded
	u.state.Total = total
	u.mu.Unlock()
}

func (u *updateManager) fail(err error) {
	u.mu.Lock()
	u.state.Downloading = false
	u.state.Stage = ""
	u.state.Error = err.Error()
	u.mu.Unlock()
}

func (u *updateManager) downloadAndApply(app *App, p updatePayload, reauthorize func() error) {
	if err := os.MkdirAll(u.root, 0700); err != nil {
		u.fail(err)
		return
	}
	temp, err := os.CreateTemp(u.root, "Sintet-update-*.exe.part")
	if err != nil {
		u.fail(err)
		return
	}
	tempName := temp.Name()
	keepTempForHelper := false
	defer func() {
		if !keepTempForHelper {
			_ = os.Remove(tempName)
		}
	}()
	defer temp.Close()
	downloadCtx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()
	var resp *http.Response
	if reauthorize != nil {
		resp, err = downloadBetaRollbackArtifact(downloadCtx, p)
	} else {
		resp, err = u.downloadResponse(downloadCtx, app, p)
	}
	if err != nil {
		u.fail(err)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		u.fail(fmt.Errorf("не удалось скачать обновление: %s", resp.Status))
		return
	}
	if resp.ContentLength > 0 && resp.ContentLength != p.Size {
		u.fail(errors.New("размер обновления не совпадает с манифестом"))
		return
	}
	u.setProgress("Скачивание Sintet", 0, 0, p.Size)
	h := sha256.New()
	reader := &updateProgressReader{r: io.LimitReader(resp.Body, p.Size+1), total: p.Size, progress: func(downloaded, total int64, percent float64) {
		u.setProgress("Скачивание Sintet", percent, downloaded, total)
	}}
	written, err := io.Copy(io.MultiWriter(temp, h), reader)
	if err != nil {
		u.fail(err)
		return
	}
	if written != p.Size || hex.EncodeToString(h.Sum(nil)) != strings.ToLower(p.SHA256) {
		u.fail(errors.New("файл обновления не прошёл проверку целостности"))
		return
	}
	if err = temp.Sync(); err != nil {
		u.fail(err)
		return
	}
	if err = temp.Close(); err != nil {
		u.fail(err)
		return
	}
	if reauthorize != nil {
		if err = reauthorize(); err != nil {
			u.rejectBetaRollback(err)
			return
		}
	}
	if p.Channel == "dev" && launcherChannel != "dev" {
		u.installDevCopy(p, tempName)
		return
	}
	current, err := os.Executable()
	if err != nil {
		u.fail(err)
		return
	}
	helper := filepath.Join(u.root, "Sintet-Updater-"+strconv.FormatInt(time.Now().UnixNano(), 10)+".exe")
	if err = copyFile(current, helper); err != nil {
		u.fail(err)
		return
	}
	defer func() {
		if !keepTempForHelper {
			_ = os.Remove(helper)
		}
	}()

	// Keep new game launches from racing the verified update handoff.
	app.contentMu.Lock()
	defer app.contentMu.Unlock()
	app.mu.RLock()
	game := app.service
	app.mu.RUnlock()
	if state := game.State(); state.Busy || state.Running {
		u.setProgress("Ждём завершения Minecraft", 100, written, p.Size)
		closeCtx, cancelClose := context.WithTimeout(context.Background(), 2*time.Minute)
		err = game.CloseGame(closeCtx)
		cancelClose()
		if err != nil {
			if errors.Is(err, context.DeadlineExceeded) {
				err = errors.New("Minecraft не завершился. Закройте игру и повторите обновление.")
			}
			u.fail(err)
			return
		}
	}
	if reauthorize != nil {
		if err = reauthorize(); err != nil {
			u.rejectBetaRollback(err)
			return
		}
	}
	if app.forceQuit.Load() {
		u.fail(context.Canceled)
		return
	}
	u.setProgress("Установка обновления", 100, written, p.Size)
	marker := filepath.Join(u.root, "update-health-"+strconv.FormatInt(time.Now().UnixNano(), 10)+".ok")
	cmd := exec.Command(helper, "--sintet-update-helper", current, tempName, strconv.Itoa(os.Getpid()), marker)
	cmd.Dir = u.root
	if err = cmd.Start(); err != nil {
		u.fail(err)
		return
	}
	keepTempForHelper = true
	if app.ctx != nil {
		app.ExitLauncher()
	}
}

type updateProgressReader struct {
	r        io.Reader
	total    int64
	read     int64
	progress func(int64, int64, float64)
}

func (r *updateProgressReader) Read(p []byte) (int, error) {
	n, err := r.r.Read(p)
	r.read += int64(n)
	if r.total > 0 {
		r.progress(r.read, r.total, float64(r.read)*100/float64(r.total))
	}
	return n, err
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0700)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(out, in)
	syncErr := out.Sync()
	closeErr := out.Close()
	if copyErr != nil {
		_ = os.Remove(dst)
		return copyErr
	}
	if syncErr != nil {
		_ = os.Remove(dst)
		return syncErr
	}
	return closeErr
}
