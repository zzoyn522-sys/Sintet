//go:build linux

package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sys/unix"
	"sintet/internal/accountfiles"
	"sintet/internal/identity"
	"sintet/internal/linuxupdate"
)

// Release packaging overrides only this Linux-specific suffix via ldflags.
var linuxReleaseSuffix = "-alpha10"

func linuxPackageVersion() string {
	return strings.TrimSpace(defaultLauncherVersion) + linuxReleaseSuffix
}
func linuxReleaseDisplayLabel() string {
	v := linuxPackageVersion()
	c := linuxupdate.VersionChannel(v)
	if c == "" {
		return v
	}
	return strings.TrimSpace(defaultLauncherVersion) + " Linux " + strings.ToUpper(c) + " " + strings.TrimPrefix(linuxReleaseSuffix, "-"+c)
}
func linuxStoreRoot() string { return filepath.Join(documentsFolder(), "sintet-launcher-alpha") }
func openLinuxUpdateStore() (*linuxupdate.Store, error) {
	exe, e := os.Executable()
	if e != nil {
		return nil, e
	}
	return linuxupdate.OpenStore(linuxStoreRoot(), exe)
}

func linuxLogicalChannel(packageVersion string) string {
	if linuxupdate.VersionChannel(packageVersion) == "test" {
		return "test"
	}
	return "stable"
}
func linuxSelectedChannelPath(root, key string) string {
	if root == "" || accountUpdateChannelPath(root, key) == "" {
		return ""
	}
	return filepath.Join(root, "accounts", key+".linux-update-channel")
}
func selectedLinuxUpdateChannel(root, key string) string {
	if p := linuxSelectedChannelPath(root, key); p != "" {
		if b, e := os.ReadFile(p); e == nil && string(b) == "test" {
			return "test"
		}
	}
	return "stable"
}
func removeLinuxTestSelection(root, key string) error {
	if p := linuxSelectedChannelPath(root, key); p != "" {
		if e := os.Remove(p); e != nil && !os.IsNotExist(e) {
			return e
		}
	}
	return nil
}
func (a *App) linuxSelection() linuxUpdateSelection {
	client, root, key := a.updateAccount()
	return linuxUpdateSelection{account: client, root: root, key: key, channel: selectedLinuxUpdateChannel(root, key)}
}
func (a *App) checkLinuxSelection(sel linuxUpdateSelection) error {
	if a.linuxSelection() != sel {
		return errors.New("Аккаунт или канал обновлений изменён. Проверьте обновления снова")
	}
	return nil
}
func linuxTesterOffer(ctx context.Context, client *identity.Client) (identity.LauncherUpdateOffer, error) {
	if client == nil || !client.HasSession() {
		return identity.LauncherUpdateOffer{}, nil
	}
	return client.LinuxTestUpdateOffer(ctx)
}
func (a *App) newLinuxUpdateClient(sel linuxUpdateSelection) (*linuxupdate.Client, error) {
	var c *linuxupdate.Client
	var e error
	if sel.channel == "test" {
		c, e = linuxupdate.NewTest(updatePublicKeyHex, func(ctx context.Context) ([]byte, error) {
			if e := a.checkLinuxSelection(sel); e != nil {
				return nil, e
			}
			offer, e := linuxTesterOffer(ctx, sel.account)
			if e != nil {
				return nil, e
			}
			if !offer.Tester {
				return nil, errors.New("Для TEST нужен бейдж тестировщика Sintet ID")
			}
			if e := a.checkLinuxSelection(sel); e != nil {
				return nil, e
			}
			return offer.Release, nil
		}, func(ctx context.Context, version string) (*http.Response, error) {
			if e := a.checkLinuxSelection(sel); e != nil {
				return nil, e
			}
			if sel.account == nil {
				return nil, errors.New("Для TEST нужен Sintet ID")
			}
			return sel.account.LinuxTestUpdateArtifact(ctx, version)
		})
	} else {
		c, e = linuxupdate.New(updatePublicKeyHex)
	}
	if e == nil {
		c.SetSelectionGuard(func() error { return a.checkLinuxSelection(sel) })
	}
	return c, e
}
func (a *App) setLinuxUpdateChannel(channel string) error {
	channel = normalizedUpdateChannel(channel)
	if channel != "stable" && channel != "test" {
		return errors.New("Недопустимый канал обновлений Linux")
	}
	u := a.updates
	if u == nil {
		return errors.New("Настройки обновлений недоступны")
	}
	u.selectionMu.Lock()
	defer u.selectionMu.Unlock()
	if u.view().Downloading {
		return errors.New("Дождитесь завершения обновления")
	}
	sel := a.linuxSelection()
	if sel.root == "" {
		return errors.New("Настройки обновлений недоступны")
	}
	if channel == "test" {
		if linuxLogicalChannel(linuxPackageVersion()) == "stable" && !linuxupdate.CanSwitch("1.1.28-test1", linuxPackageVersion()) {
			return errors.New("Сначала обновите официальную версию Alpha")
		}
		p := linuxSelectedChannelPath(sel.root, sel.key)
		if sel.account == nil || p == "" {
			return errors.New("Для TEST нужен Sintet ID")
		}
		ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
		defer cancel()
		offer, e := linuxTesterOffer(ctx, sel.account)
		if e != nil {
			return e
		}
		if !offer.Tester {
			return errors.New("Для TEST нужен бейдж тестировщика Sintet ID")
		}
		if e := a.checkLinuxSelection(sel); e != nil {
			return e
		}
		if e := accountfiles.Write(p, []byte("test")); e != nil {
			return e
		}
	} else {
		if e := a.checkLinuxSelection(sel); e != nil {
			return e
		}
		if e := removeLinuxTestSelection(sel.root, sel.key); e != nil {
			return e
		}
	}
	u.mu.Lock()
	u.linuxPayload = linuxupdate.Release{}
	u.linuxSelection = linuxUpdateSelection{}
	u.state = updateView{CurrentVersion: linuxPackageVersion(), Channel: channel}
	u.mu.Unlock()
	return nil
}
func (a *App) linuxUpdateState() updateView {
	u := a.updates
	if u == nil {
		return updateView{CurrentVersion: linuxPackageVersion(), Channel: "stable"}
	}
	u.mu.RLock()
	v, sel := u.state, u.linuxSelection
	v.Notes = append([]string(nil), v.Notes...)
	u.mu.RUnlock()
	if (v.Available || v.CanReturn || v.Tester || v.LinuxRollback) && a.checkLinuxSelection(sel) != nil {
		v.Available = false
		v.CanReturn = false
		v.Tester = false
		v.LinuxRollback = false
		v.Channel = "stable"
	}
	return v
}
func (a *App) checkLinuxUpdates() updateView {
	u := a.updates
	if u == nil {
		return updateView{CurrentVersion: linuxPackageVersion(), Channel: "stable", LinuxStatus: "Проверка обновлений недоступна"}
	}
	u.selectionMu.Lock()
	defer u.selectionMu.Unlock()
	u.mu.Lock()
	if u.state.Downloading || u.state.Checking {
		v := u.state
		u.mu.Unlock()
		return v
	}
	sel := a.linuxSelection()
	u.state = updateView{CurrentVersion: linuxPackageVersion(), Channel: sel.channel, Checking: true, LinuxStatus: "Проверяем обновления Linux"}
	u.linuxPayload = linuxupdate.Release{}
	u.linuxSelection = sel
	u.mu.Unlock()
	v := updateView{CurrentVersion: linuxPackageVersion(), Channel: sel.channel}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	badge, badgeErr := linuxTesterOffer(ctx, sel.account)
	cancel()
	v.Tester = badgeErr == nil && badge.Tester
	fallback := false
	// If authorization is unavailable, only the official selector remains. A
	// running TEST binary is never changed automatically; return requires click.
	if sel.channel == "test" && !v.Tester {
		if a.checkLinuxSelection(sel) == nil && removeLinuxTestSelection(sel.root, sel.key) == nil {
			sel.channel = "stable"
			v.Channel = "stable"
			fallback = true
		}
	}
	v.OfficialOnly = sel.channel == "stable"
	var offer linuxupdate.Release
	store, e := openLinuxUpdateStore()
	if e != nil {
		v.LinuxStatus = "Для обновлений установите пакет через python3 manage.py install."
	} else {
		v.LinuxManaged = true
		v.LinuxRollback = store.CanRollback() && sel.channel == linuxLogicalChannel(linuxPackageVersion()) && (sel.channel != "test" || v.Tester)
		c, err := a.newLinuxUpdateClient(sel)
		if err == nil {
			if sel.channel == "test" {
				switch {
				case !v.Tester:
					err = errors.New("Для TEST нужен бейдж тестировщика Sintet ID")
				case len(badge.Release) == 0:
					err = linuxupdate.ErrMissing
				default:
					offer, err = c.Parse(badge.Release)
				}
			} else {
				offer, err = c.Check(context.Background())
			}
		}
		switch {
		case errors.Is(err, linuxupdate.ErrMissing):
			v.LinuxStatus = "Подписанный релиз этого канала пока не опубликован."
		case err != nil:
			v.LinuxStatus = "Не удалось проверить подписанное обновление Linux."
			v.Error = err.Error()
		case sel.channel == "stable" && linuxLogicalChannel(linuxPackageVersion()) == "test":
			v.CanReturn = linuxupdate.CanSwitch(offer.Version, linuxPackageVersion())
			if v.CanReturn {
				v.LinuxStatus = "Доступен возврат на официальную Alpha."
			} else {
				v.LinuxStatus = "Официальная версия с поддержкой каналов ещё недоступна."
			}
		case sel.channel == "test" && linuxLogicalChannel(linuxPackageVersion()) == "stable":
			v.Available = linuxupdate.CanSwitch(offer.Version, linuxPackageVersion())
			if v.Available {
				v.LinuxStatus = "Доступен переход на TEST."
			} else {
				v.LinuxStatus = "Сначала обновите официальную версию Alpha."
			}
		case linuxupdate.Newer(offer.Version, linuxPackageVersion()):
			v.Available = true
			v.LinuxStatus = "Доступно подписанное обновление " + offer.Version
		default:
			v.LinuxStatus = "Установлена актуальная версия выбранного канала."
		}
		if v.Available || v.CanReturn {
			v.LatestVersion = offer.Version
			v.LatestLabel = offer.Version
			v.Notes = append([]string(nil), offer.Notes...)
		}
	}
	if fallback {
		v.LinuxStatus = "TEST недоступен текущему аккаунту. " + v.LinuxStatus
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	if a.checkLinuxSelection(sel) != nil {
		v.Tester = false
		v.Available = false
		v.CanReturn = false
		v.LinuxRollback = false
		v.Channel = "stable"
		v.LatestVersion = ""
		v.LatestLabel = ""
		v.Notes = nil
		v.LinuxStatus = "Аккаунт или канал изменён. Проверьте обновления снова."
		u.linuxPayload = linuxupdate.Release{}
		u.linuxSelection = linuxUpdateSelection{}
	} else {
		u.linuxSelection = sel
		if v.Available || v.CanReturn {
			u.linuxPayload = offer
		}
	}
	u.state = v
	return v
}
func (a *App) installLinuxUpdate() error    { return a.beginLinuxChange(false, false) }
func (a *App) returnLinuxToOfficial() error { return a.beginLinuxChange(true, false) }
func (a *App) RollbackLinuxUpdate() error   { return a.beginLinuxChange(false, true) }
func (a *App) beginLinuxChange(returnOfficial, rollback bool) error {
	u := a.updates
	if u == nil {
		return errors.New("Обновления Linux недоступны")
	}
	u.selectionMu.Lock()
	defer u.selectionMu.Unlock()
	u.mu.RLock()
	v, p, sel := u.state, u.linuxPayload, u.linuxSelection
	u.mu.RUnlock()
	if v.Checking || v.Downloading || !v.LinuxManaged {
		return errors.New("Нет доступного обновления Linux")
	}
	if e := a.checkLinuxSelection(sel); e != nil {
		return e
	}
	switchChannel := false
	if rollback {
		if !v.LinuxRollback {
			return errors.New("Нет доступного отката")
		}
	} else if returnOfficial {
		if !v.CanReturn || sel.channel != "stable" || p.Channel != "alpha" || !linuxupdate.CanSwitch(p.Version, linuxPackageVersion()) {
			return errors.New("Возврат на Alpha недоступен")
		}
		switchChannel = true
	} else {
		if !v.Available || p.Channel == "" || sel.channel != linuxLogicalChannel(p.Version) {
			return errors.New("Проверьте обновления снова")
		}
		switchChannel = sel.channel == "test" && linuxLogicalChannel(linuxPackageVersion()) == "stable"
		if !switchChannel && !linuxupdate.Newer(p.Version, linuxPackageVersion()) {
			return errors.New("Недопустимая версия обновления")
		}
		if switchChannel && !linuxupdate.CanSwitch(p.Version, linuxPackageVersion()) {
			return errors.New("Сначала обновите Alpha")
		}
	}
	if sel.channel == "test" {
		ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
		offer, e := linuxTesterOffer(ctx, sel.account)
		cancel()
		if e != nil {
			return e
		}
		if !offer.Tester {
			return errors.New("TEST недоступен текущему аккаунту")
		}
		if e := a.checkLinuxSelection(sel); e != nil {
			return e
		}
	}
	u.mu.Lock()
	u.state.Downloading = true
	u.state.Percent = 0
	u.state.Downloaded = 0
	u.state.Total = p.Size
	u.state.Error = ""
	u.state.Stage = "Подготовка обновления"
	u.mu.Unlock()
	go a.applyLinuxChange(p, sel, switchChannel, rollback)
	return nil
}
func (a *App) applyLinuxChange(p linuxupdate.Release, sel linuxUpdateSelection, switchChannel, rollback bool) {
	u := a.updates
	fail := func(e error) {
		u.fail(e)
		u.mu.Lock()
		u.state.Available = false
		u.state.CanReturn = false
		u.state.LinuxRollback = false
		u.linuxPayload = linuxupdate.Release{}
		u.mu.Unlock()
	}
	a.contentMu.Lock()
	defer a.contentMu.Unlock()
	a.mu.RLock()
	game := a.service
	a.mu.RUnlock()
	if game == nil || a.forceQuit.Load() {
		fail(errors.New("Launcher is closing"))
		return
	}
	if state := game.State(); state.Busy || state.Running {
		fail(errors.New("Закройте Minecraft перед обновлением"))
		return
	}
	if e := a.checkLinuxSelection(sel); e != nil {
		fail(e)
		return
	}
	store, e := openLinuxUpdateStore()
	if e != nil {
		fail(e)
		return
	}
	if rollback {
		if sel.channel == "test" {
			ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
			offer, err := linuxTesterOffer(ctx, sel.account)
			cancel()
			if err != nil || !offer.Tester {
				fail(errors.New("TEST недоступен текущему аккаунту"))
				return
			}
		}
		if e := a.checkLinuxSelection(sel); e != nil {
			fail(e)
			return
		}
		e = store.Rollback()
	} else {
		client, err := a.newLinuxUpdateClient(sel)
		e = err
		if e == nil {
			progress := func(n, total int64) {
				u.setProgress("Скачивание Sintet", 100*float64(n)/float64(total), n, total)
			}
			if switchChannel {
				e = client.StageSwitch(context.Background(), p, store, progress)
			} else {
				e = client.Stage(context.Background(), p, store, progress)
			}
		}
	}
	if e != nil {
		fail(e)
		return
	}
	u.mu.Lock()
	u.state.Available = false
	u.state.CanReturn = false
	u.state.Downloading = false
	u.state.LinuxRollback = false
	u.state.Stage = ""
	u.state.LinuxStatus = "Пакет установлен. Перезапустите Sintet."
	u.mu.Unlock()
	if a.ctx == nil {
		return
	}
	exe, e := os.Executable()
	if e == nil {
		child := exec.Command(exe, "--sintet-update-helper", strconv.Itoa(os.Getpid()))
		if e = child.Start(); e == nil {
			_ = child.Process.Release()
			a.ExitLauncher()
			return
		}
	}
	fail(fmt.Errorf("Обновление установлено. Откройте Sintet через меню приложений: %v", e))
}
func runUpdateHelper(args []string) int {
	if len(args) != 1 {
		return 1
	}
	pid, e := strconv.Atoi(args[0])
	if e != nil || pid <= 1 || pid == os.Getpid() {
		return 1
	}
	exe, e := os.Executable()
	if e != nil {
		return 1
	}
	store, e := linuxupdate.OpenRelaunchStore(linuxStoreRoot(), exe)
	if e != nil {
		return 1
	}
	// pidfd is only a wait handle; no signals and no process termination.
	fd, e := unix.PidfdOpen(pid, 0)
	if e == nil {
		defer unix.Close(fd)
		parentExe, e := os.Readlink(fmt.Sprintf("/proc/%d/exe", pid))
		if e == nil {
			actual, err := filepath.EvalSymlinks(exe)
			if err != nil || parentExe != actual {
				return 1
			}
		} else if !os.IsNotExist(e) {
			return 1
		}
		deadline := time.Now().Add(30 * time.Second)
		wait := []unix.PollFd{{Fd: int32(fd), Events: unix.POLLIN}}
		for {
			remain := time.Until(deadline)
			if remain <= 0 {
				return 1
			}
			n, err := unix.Poll(wait, int(remain.Milliseconds())+1)
			if errors.Is(err, unix.EINTR) {
				continue
			}
			if err != nil || n == 0 || wait[0].Revents&(unix.POLLIN|unix.POLLHUP) == 0 {
				return 1
			}
			break
		}
	} else if !errors.Is(e, unix.ESRCH) {
		return 1
	}
	target, e := store.RelaunchTarget()
	if e != nil {
		return 1
	}
	child := exec.Command(target, "--sintet-skip-update")
	if e = child.Start(); e != nil {
		return 1
	}
	_ = child.Process.Release()
	return 0
}
