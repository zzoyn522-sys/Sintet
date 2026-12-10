package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"sintet/internal/accountfiles"
	"sintet/internal/identity"
	"sintet/internal/launcher"
	"sintet/internal/packsync"
	"sintet/internal/workshop"
	"sintet/internal/worldsync"
)

const worldTransferPath = "/api/world-transfer"
const worldTransferLimit = 4 << 30

type worldTransfer struct {
	ID        string `json:"id"`
	Room      string `json:"room_code"`
	Sender    string `json:"sender"`
	Recipient string `json:"recipient"`
	Phase     string `json:"phase"`
	Pack      string `json:"pack_digest"`
	Digest    string `json:"snapshot_digest"`
	Staged    string `json:"staged_digest"`
	World     string `json:"world_id"`
	Bytes     int64  `json:"world_bytes"`
}

type worldTransferView struct {
	ID        string `json:"id,omitempty"`
	Available bool   `json:"available"`
	Mine      bool   `json:"mine"`
	Sender    string `json:"sender,omitempty"`
	Recipient string `json:"recipient,omitempty"`
	Waiting   bool   `json:"waiting"`
	Phase     string `json:"phase"`
	Label     string `json:"label"`
	Failure   string `json:"failure"`
	Launch    bool   `json:"launch"`
}

type hostedWorldSource struct {
	transfer, directory, run, profile string
}

type transferredWorld struct {
	Transfer string `json:"transfer"`
	Profile  string `json:"profile"`
	Path     string `json:"path"`
	Digest   string `json:"digest"`
}

type savedLobbyWorld struct {
	ID       string `json:"id"`
	Sender   string `json:"publisher_id"`
	Name     string `json:"pack_name"`
	Bytes    int64  `json:"world_bytes"`
	Digest   string `json:"snapshot_digest"`
	Pack     string `json:"pack_digest"`
	Revision int64  `json:"revision"`
}

type worldHandoff struct {
	savedFor string
	saved    []savedLobbyWorld

	current      *worldTransfer
	source       hostedWorldSource
	local        transferredWorld
	cancel       context.CancelFunc
	stage        string
	failure      string
	attempt      string
	available    bool
	serviceRoom  string
	openWorld    string
	openProfile  string
	openRoom     string
	openEpoch    int64
	openUntil    time.Time
	checkedOpen  time.Time
	lastPollRoom string
	lastPollAt   time.Time
}

func (m *socialManager) worldTransferViewLocked() worldTransferView {
	w := &m.worldHandoff
	view := worldTransferView{}
	room := m.state.Room
	if room == nil || m.state.LobbyProvider != "sintet" {
		return worldTransferView{}
	}
	if room.HostEpoch > 0 {
		view.Phase = "committed"
	}
	if w.current != nil && w.current.Room == room.Code && w.current.Phase != "cancelled" {
		view.Failure, view.Label = w.failure, w.stage
		view.ID = w.current.ID
		view.Mine = w.current.Sender == m.account
		view.Sender, view.Recipient = w.current.Sender, w.current.Recipient
		view.Phase = w.current.Phase
		view.Waiting = w.cancel != nil
		view.Launch = view.Phase == "committed" && room.Host == m.account && w.current.Recipient == m.account && !m.state.WorldReady
	}
	view.Available = w.available && w.serviceRoom == room.Code && room.Host == m.account && m.state.WorldReady &&
		!room.manual() && m.hostPack != nil && (view.Phase == "" || view.Phase == "committed")
	return view
}

func worldControl(ctx context.Context, client *identity.Client, room string, body map[string]any) (*worldTransfer, error) {
	method, path := http.MethodGet, worldTransferPath+"?room="+room
	var input io.Reader
	if body != nil {
		method, path = http.MethodPost, worldTransferPath
		data, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		input = bytes.NewReader(data)
	}
	response, err := client.WorldTransferRequest(ctx, method, path, input)
	if err != nil {
		return nil, err
	}
	defer response.Close()
	var result struct{ Transfer *worldTransfer }
	err = json.NewDecoder(io.LimitReader(response, 32<<10)).Decode(&result)
	return result.Transfer, err
}

func worldAdvance(ctx context.Context, client *identity.Client, row worldTransfer, action, digest string) (*worldTransfer, error) {
	return worldControl(ctx, client, row.Room, map[string]any{"action": action, "id": row.ID, "digest": digest})
}

func (m *socialManager) pollWorldTransfer(room *socialRoom, client *identity.Client, account string, force bool) {
	if room == nil || client == nil {
		return
	}
	m.mu.Lock()
	w := &m.worldHandoff
	interval := 10 * time.Second
	if w.current != nil && w.current.Phase != "cancelled" && w.current.Phase != "committed" {
		interval = 3 * time.Second
	}
	if !force && w.lastPollRoom == room.Code && time.Since(w.lastPollAt) < interval {
		m.mu.Unlock()
		return
	}
	w.lastPollRoom, w.lastPollAt = room.Code, time.Now()
	m.mu.Unlock()
	ctx, cancel := context.WithTimeout(m.ctx, 4*time.Second)
	defer cancel()
	row, err := worldControl(ctx, client, room.Code, nil)
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.state.Room == nil || m.state.Room.Code != room.Code || m.client != client || m.account != account {
		return
	}
	w = &m.worldHandoff
	w.serviceRoom, w.available = room.Code, err == nil
	if err != nil {
		return // Short service failures must not reset a transfer in progress.
	}
	if row != nil && row.Phase == "cancelled" && w.cancel != nil && w.current != nil && w.current.ID == row.ID {
		w.cancel()
	}
	if row == nil && w.cancel != nil {
		return
	}
	if w.current == nil || row == nil || w.current.ID != row.ID {
		w.attempt, w.failure = "", ""
	}
	if row != nil && row.Phase == "committed" && row.Recipient == account && room.Host == account && m.hostProfile == "" {
		if local, err := m.loadWorldReceipt(row.ID); err == nil {
			w.local = local
		}
	}
	w.current = row
	if row != nil && row.Phase == "prepared" && row.Sender == account &&
		w.source.transfer != row.ID && w.cancel == nil && w.failure == "" {
		if row.Staged != "" {
			w.failure = "Отправка прервалась. Можно продолжить с сохранённого снимка."
		} else {
			w.failure = "Снимок не успел сохраниться. Отмени передачу и начни её заново."
		}
	}
	m.startWorldTransferLocked(client, account)
}

func (m *socialManager) worldAction(ctx context.Context, action, target string) error {
	m.mu.Lock()
	room, client, account := m.state.Room, m.client, m.account
	view := m.worldTransferViewLocked()
	w := &m.worldHandoff
	row, snapshot, roster := w.current, m.hostPack, append([]socialMember(nil), m.state.Members...)
	m.mu.Unlock()
	if client == nil || m.snapshot().LobbyProvider != "sintet" {
		return errors.New("передача миров требует Sintet ID")
	}
	if action == "world-list" {
		return m.listSavedWorlds(ctx, client)
	}
	if action == "world-resume" {
		return m.resumeSavedWorld(target, client)
	}
	if room == nil {
		return errors.New("передача мира доступна в лобби Sintet ID")
	}
	switch action {
	case "world-offer":
		if !view.Available || snapshot == nil {
			return errors.New("сначала открой мир из сборки лобби для сети")
		}
		if !slices.ContainsFunc(roster, func(member socialMember) bool {
			return member.ID == target && !member.Leader && lobbyProvider(member.Provider) == "sintet"
		}) {
			return errors.New("выбери участника с профилем Sintet ID")
		}
		game := m.app.service.State()
		if !game.Running || game.GameAccount != account {
			return errors.New("открытый мир должен быть запущен из текущего Sintet ID")
		}
		directory, size, err := worldsync.Active(game.Directory)
		if err != nil {
			return err
		}
		if size <= 0 || size > worldTransferLimit {
			return errors.New("мир должен занимать до 4 ГБ")
		}
		offered, err := worldControl(ctx, client, room.Code, map[string]any{
			"action": "offer", "room": room.Code, "recipient": target, "pack": snapshot.Manifest.Digest, "size": size,
		})
		if err != nil {
			return err
		}
		if offered == nil {
			return errors.New("не удалось отправить предложение")
		}
		m.mu.Lock()
		w.current = offered
		w.source = hostedWorldSource{offered.ID, directory, game.GameBridgeRun, game.Profile}
		w.failure, w.attempt = "", ""
		m.mu.Unlock()
		return nil
	case "world-accept", "world-retry":
		m.mu.Lock()
		defer m.mu.Unlock()
		current := w.current
		if current == nil || current.Room != room.Code || m.account != account || m.client != client ||
			m.state.Room == nil || m.state.Room.Code != room.Code || w.cancel != nil {
			return errors.New("предложение о передаче уже недоступно")
		}
		switch action {
		case "world-accept":
			if target != current.ID || current.Phase != "offered" || current.Recipient != account {
				return errors.New("подтверди действующее предложение о передаче мира")
			}
			w.attempt = ""
			accepted := *current
			m.runWorldJobLocked("prepare:"+accepted.ID, "Проверяем сборку и место на диске", func(task context.Context) error {
				return m.prepareWorldRecipient(task, client, accepted)
			})
		case "world-retry":
			w.attempt, w.failure = "", ""
			if current.Phase == "prepared" && current.Sender == account && w.source.transfer != current.ID {
				if current.Staged == "" {
					return errors.New("снимок не сохранился; начни передачу заново")
				}
				saved := *current
				m.runWorldJobLocked("send:"+saved.ID, "Продолжаем отправку снимка", func(task context.Context) error {
					return m.resumeWorldUpload(task, client, saved)
				})
			} else {
				m.startWorldTransferLocked(client, account)
			}
		}
		return nil
	case "world-cancel":
		if row == nil || row.Room != room.Code {
			return nil
		}
		updated, err := worldAdvance(ctx, client, *row, "cancel", "")
		if err != nil {
			return err
		}
		m.mu.Lock()
		if w.cancel != nil {
			w.cancel()
		}
		w.current, w.stage, w.failure = updated, "", ""
		m.mu.Unlock()
		return nil
	case "world-launch":
		return m.launchTransferredWorld(room)
	}
	return nil
}

func (m *socialManager) runWorldJobLocked(key, label string, run func(context.Context) error) {
	w := &m.worldHandoff
	if w.cancel != nil || key == w.attempt {
		return
	}
	ctx, cancel := context.WithTimeout(m.ctx, 40*time.Minute)
	w.cancel, w.attempt, w.stage, w.failure = cancel, key, label, ""
	go func() {
		defer cancel()
		err := run(ctx)
		if err != nil && !errors.Is(err, context.Canceled) {
			m.logError(err)
		}
		m.mu.Lock()
		defer m.mu.Unlock()
		w.cancel = nil
		w.stage = ""
		if err != nil && (w.current == nil || w.current.Phase != "cancelled") && !errors.Is(err, context.Canceled) {
			w.failure = worldTransferError(err)
		}
	}()
}

func worldTransferError(err error) string {
	if launcher.IsDiskFull(err) {
		return "Недостаточно места на диске для передачи мира."
	}
	var fileError *os.PathError
	if errors.As(err, &fileError) {
		return "Не удалось прочитать или записать файлы мира. Попробуй ещё раз."
	}
	return err.Error()
}

func (m *socialManager) startWorldTransferLocked(client *identity.Client, account string) {
	w := &m.worldHandoff
	row := w.current
	if row == nil || m.state.Room == nil || row.Room != m.state.Room.Code {
		return
	}
	switch {
	case row.Phase == "prepared" && row.Sender == account && w.source.transfer == row.ID:
		source := w.source
		m.runWorldJobLocked("send:"+row.ID, "Сохраняем и закрываем Minecraft", func(ctx context.Context) error {
			return m.sendWorld(ctx, client, *row, source)
		})
	case row.Phase == "published" && row.Recipient == account:
		m.runWorldJobLocked("receive:"+row.ID, "Загружаем и проверяем мир", func(ctx context.Context) error {
			return m.receiveWorld(ctx, client, *row)
		})
	}
}

func (m *socialManager) worldStage(text string) {
	m.mu.Lock()
	m.worldHandoff.stage = text
	m.mu.Unlock()
}

func (m *socialManager) prepareWorldRecipient(ctx context.Context, client *identity.Client, row worldTransfer) error {
	if err := m.app.service.CheckDiskSpace(row.Bytes * 2); err != nil {
		return err
	}
	m.mu.Lock()
	plan := m.guestPack
	if plan == nil || plan.host != row.Sender || plan.manifest.Digest != row.Pack {
		m.mu.Unlock()
		return errors.New("дождись сверки сборки лобби")
	}
	m.mu.Unlock()
	if !m.app.remotePackBusy.CompareAndSwap(false, true) {
		return errors.New("дождись текущей операции со сборкой")
	}
	defer m.app.remotePackBusy.Store(false)
	candidate := ""
	if receipt, err := m.loadWorldReceipt(row.ID); err == nil {
		candidate = receipt.Profile
	}
	profile, matching, err := m.exactWorldPack(ctx, plan, candidate, row.Pack)
	if err != nil {
		return err
	}
	if !matching {
		m.worldStage("Подготавливаем сборку друга")
		m.mu.Lock()
		copyPlan := *plan
		m.mu.Unlock()
		copyPlan.profile = ""
		profile, err = m.downloadLobbyPack(ctx, &copyPlan)
		if err != nil {
			return err
		}
	}
	local := transferredWorld{Transfer: row.ID, Profile: profile}
	if err := m.saveWorldReceipt(local); err != nil {
		return err
	}
	if !m.app.service.Installed(profile) {
		// The recipient confirmed the restart before this job started. Keep the
		// game open during downloads and close it only when installation needs it.
		if m.app.service.State().Running {
			m.worldStage("Закрываем Minecraft для установки сборки")
			if err := m.closeLobbyGame(ctx); err != nil {
				return err
			}
		}
		m.worldStage("Устанавливаем Minecraft и загрузчик")
		if err := m.installLobbyProfile(ctx, plan, profile); err != nil {
			return err
		}
		if !m.app.service.Installed(profile) {
			return errors.New("не удалось завершить установку сборки Minecraft")
		}
	}
	m.mu.Lock()
	m.worldHandoff.local = local
	m.mu.Unlock()
	_, err = worldAdvance(ctx, client, row, "prepare", "")
	return err
}

func (m *socialManager) exactWorldPack(ctx context.Context, plan *guestPack, candidate, pack string) (string, bool, error) {
	m.mu.Lock()
	profile := plan.profile
	m.mu.Unlock()
	service := m.app.service
	m.app.mu.RLock()
	mode := m.app.settings.InstanceMode
	m.app.mu.RUnlock()
	for _, id := range []string{candidate, profile} {
		if id == "" {
			continue
		}
		var dir string
		var meta packsync.Manifest
		if service.Installed(id) {
			info, err := service.ProfileIdentity(id)
			if err != nil {
				return "", false, err
			}
			dir, err = service.ProfileDirectory(id, mode)
			if err != nil {
				return "", false, err
			}
			meta = packMeta(info, "")
		} else if id == candidate && strings.HasPrefix(id, "build-p2p-") && filepath.Base(id) == id {
			dir = filepath.Join(service.Root, "instances", id)
			if info, err := os.Lstat(dir); err != nil || !info.IsDir() {
				continue
			}
			meta = plan.manifest
		} else {
			continue
		}
		local, err := packsync.Scan(ctx, dir, meta, m.packCache())
		if err != nil {
			return "", false, err
		}
		if local.Manifest.Digest == pack {
			return id, true, nil
		}
	}
	return "", false, nil
}

func (m *socialManager) sendWorld(ctx context.Context, client *identity.Client, row worldTransfer, source hostedWorldSource) error {
	service := m.app.service
	game := service.State()
	if game.Running {
		current, _, err := worldsync.Active(game.Directory)
		if err != nil || current != source.directory || game.GameBridgeRun != source.run || game.Profile != source.profile || game.GameAccount != row.Sender {
			return errors.New("хост сменил мир или профиль во время подготовки")
		}
		if err := m.closeLobbyGame(ctx); err != nil {
			return err
		}
	}
	if locked, err := worldsync.InUse(source.directory); err != nil || locked {
		return errors.New("Minecraft ещё сохраняет мир")
	}
	pack, err := m.captureHostPack(ctx, source.profile)
	if err != nil || pack.Manifest.Digest != row.Pack {
		return errors.New("сборка изменилась во время передачи")
	}
	m.worldStage("Готовим финальный снимок мира")
	manifest, err := worldsync.Scan(ctx, source.directory, m.worldCache(), row.Pack)
	if err != nil {
		return err
	}
	data, err := json.Marshal(manifest)
	if err != nil {
		return err
	}
	root := worldTransferPath + "/" + row.ID
	if err := putWorld(ctx, client, root+"/manifest", bytes.NewReader(data)); err != nil {
		return err
	}
	m.worldStage("Передаём мир")
	return m.uploadWorldBlocks(ctx, client, row, manifest)
}

func (m *socialManager) resumeWorldUpload(ctx context.Context, client *identity.Client, row worldTransfer) error {
	if m.app.service.State().Running {
		return errors.New("Minecraft снова запущен. Отмени старую передачу и открой новую, чтобы включить свежие изменения.")
	}
	response, err := client.WorldTransferRequest(ctx, http.MethodGet, worldTransferPath+"/"+row.ID+"/manifest", nil)
	if err != nil {
		return err
	}
	defer response.Close()
	var manifest worldsync.Manifest
	if err := json.NewDecoder(io.LimitReader(response, 8<<20)).Decode(&manifest); err != nil ||
		manifest.Digest != row.Staged || manifest.PackDigest != row.Pack {
		return errors.New("не удалось подтвердить сохранённый снимок мира")
	}
	return m.uploadWorldBlocks(ctx, client, row, manifest)
}

func (m *socialManager) uploadWorldBlocks(ctx context.Context, client *identity.Client, row worldTransfer, manifest worldsync.Manifest) error {
	root := worldTransferPath + "/" + row.ID
	blocks, err := manifest.Blocks()
	if err != nil {
		return err
	}
	for hash := range blocks {
		reused, err := reuseWorldBlock(ctx, client, root+"/block/"+hash)
		if err != nil {
			return err
		}
		if reused {
			continue
		}
		file, err := os.Open(filepath.Join(m.worldCache(), hash))
		if err != nil {
			return err
		}
		err = errors.Join(putWorld(ctx, client, root+"/block/"+hash, file), file.Close())
		if err != nil {
			return err
		}
	}
	_, err = worldAdvance(ctx, client, row, "publish", manifest.Digest)
	return err
}

func reuseWorldBlock(ctx context.Context, client *identity.Client, path string) (bool, error) {
	response, err := client.WorldTransferRequest(ctx, http.MethodPost, path, nil)
	if err != nil {
		return false, err
	}
	defer response.Close()
	var result struct{ Reused bool }
	err = json.NewDecoder(io.LimitReader(response, 4096)).Decode(&result)
	return result.Reused, err
}

func putWorld(ctx context.Context, client *identity.Client, path string, body io.Reader) error {
	response, err := client.WorldTransferRequest(ctx, http.MethodPut, path, body)
	if err != nil {
		return err
	}
	defer response.Close()
	_, err = io.Copy(io.Discard, io.LimitReader(response, 4096))
	return err
}

func (m *socialManager) receiveWorld(ctx context.Context, client *identity.Client, row worldTransfer) error {
	local, err := m.loadWorldReceipt(row.ID)
	if err != nil {
		return err
	}
	if local.Digest != row.Digest || local.Path == "" {
		local.Path, err = m.downloadWorldCopy(ctx, client, worldTransferPath+"/"+row.ID, local.Profile, savedLobbyWorld{ID: row.World, Sender: row.Sender, Bytes: row.Bytes, Digest: row.Digest, Pack: row.Pack})
		if err != nil {
			return err
		}
		local.Digest = row.Digest
		if err := m.saveWorldReceipt(local); err != nil {
			return err
		}
	}
	m.mu.Lock()
	m.worldHandoff.local = local
	m.mu.Unlock()
	_, err = worldAdvance(ctx, client, row, "commit", row.Digest)
	return err
}

func (m *socialManager) downloadWorldCopy(ctx context.Context, client *identity.Client, root, profile string, saved savedLobbyWorld) (string, error) {
	response, err := client.WorldTransferRequest(ctx, http.MethodGet, root+"/manifest", nil)
	if err != nil {
		return "", err
	}
	var manifest worldsync.Manifest
	err = json.NewDecoder(io.LimitReader(response, 8<<20)).Decode(&manifest)
	response.Close()
	if err != nil || manifest.Digest != saved.Digest || manifest.PackDigest != saved.Pack {
		return "", errors.New("контрольная сумма снимка не совпала")
	}
	if err := m.app.service.CheckDiskSpace(saved.Bytes * 2); err != nil {
		return "", err
	}
	if err := worldsync.Receive(ctx, manifest, m.worldCache(), func(ctx context.Context, hash string) (io.ReadCloser, error) {
		return client.WorldTransferRequest(ctx, http.MethodGet, root+"/block/"+hash, nil)
	}); err != nil {
		return "", err
	}
	if m.app.service.State().Running {
		m.worldStage("Закрываем Minecraft перед запуском полученного мира")
	}
	if err := m.closeLobbyGame(ctx); err != nil {
		return "", err
	}
	m.app.mu.RLock()
	mode := m.app.settings.InstanceMode
	m.app.mu.RUnlock()
	dir, err := m.app.service.ProfileDirectory(profile, mode)
	if err != nil {
		return "", err
	}
	info, err := m.app.service.ProfileIdentity(profile)
	if err != nil {
		return "", err
	}
	current, err := packsync.Scan(ctx, dir, packMeta(info, ""), m.packCache())
	if err != nil || current.Manifest.Digest != saved.Pack {
		return "", errors.New("сборка изменилась после подготовки; начните передачу заново")
	}
	saves := filepath.Join(dir, "saves")
	if err := os.MkdirAll(saves, 0700); err != nil {
		return "", err
	}
	m.worldStage("Устанавливаем проверенный мир")
	path, err := worldsync.Install(ctx, manifest, saved.Pack, m.worldCache(), saves, func(world string) error {
		return workshop.PrepareWorldForHost(world, saved.Sender)
	})
	if err != nil {
		return "", err
	}
	return path, nil
}

func (m *socialManager) worldCache() string {
	return filepath.Join(m.app.service.Root, ".sintet", "world-transfer", "blocks")
}

func (m *socialManager) worldReceipt(id string) (string, error) {
	if !lobbyGameUUID.MatchString(id) {
		return "", errors.New("некорректный ID передачи мира")
	}
	return filepath.Join(filepath.Dir(m.worldCache()), "receipts", id+".json"), nil
}

func (m *socialManager) saveWorldReceipt(local transferredWorld) error {
	path, err := m.worldReceipt(local.Transfer)
	if err != nil {
		return err
	}
	data, err := json.Marshal(local)
	if err != nil {
		return err
	}
	return accountfiles.Write(path, data)
}

func (m *socialManager) loadWorldReceipt(id string) (transferredWorld, error) {
	path, err := m.worldReceipt(id)
	if err != nil {
		return transferredWorld{}, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return transferredWorld{}, errors.New("подготовь сборку на этом компьютере перед получением мира")
	}
	var local transferredWorld
	if err := json.Unmarshal(data, &local); err != nil || local.Transfer != id || local.Profile == "" {
		return transferredWorld{}, errors.New("не удалось открыть данные подготовленной сборки")
	}
	return local, nil
}

func (m *socialManager) launchTransferredWorld(room *socialRoom) error {
	m.mu.Lock()
	w := m.worldHandoff
	account := m.account
	m.mu.Unlock()
	if room == nil || room.Host != account || w.current == nil || w.current.Phase != "committed" || w.current.Recipient != account {
		return errors.New("передача ещё не завершена")
	}
	local, err := m.loadWorldReceipt(w.current.ID)
	if err != nil || local.Digest != w.current.Digest || local.Path == "" {
		return errors.New("копия полученного мира недоступна")
	}
	return m.launchWorldCopy(room, local)
}

func (m *socialManager) launchWorldCopy(room *socialRoom, local transferredWorld) error {
	if stat, err := os.Lstat(filepath.Join(local.Path, "level.dat")); err != nil || !stat.Mode().IsRegular() {
		return errors.New("файлы полученного мира больше недоступны")
	}
	selection, err := m.prepareLobbyHost(m.ctx, local.Profile)
	if err != nil {
		return err
	}
	m.mu.Lock()
	m.applyLobbyHostLocked(selection)
	m.mu.Unlock()
	err = m.app.launchSharedInstance(local.Profile, m.lobbyPlayerName(), launchDestination{world: filepath.Base(local.Path)}, true, nil, "", false)
	if err != nil {
		return err
	}
	m.mu.Lock()
	m.worldHandoff.openWorld, m.worldHandoff.openProfile = local.Path, local.Profile
	m.worldHandoff.openRoom, m.worldHandoff.openEpoch = room.Code, room.HostEpoch
	m.worldHandoff.openUntil = time.Now().Add(4 * time.Minute)
	m.worldHandoff.checkedOpen = time.Time{}
	m.mu.Unlock()
	return nil
}

func (m *socialManager) resumeAfterHostChanged(room *socialRoom, account string) {
	if room.Host == account {
		// The receiver installs the world before committing the handoff.
		m.mu.Lock()
		received := m.worldHandoff.local
		m.mu.Unlock()
		if received.Profile != "" {
			go func() {
				if err := m.launchTransferredWorld(room); err != nil {
					m.mu.Lock()
					m.worldHandoff.failure = fmt.Sprintf("Мир получен. %s", strings.TrimSpace(err.Error()))
					m.mu.Unlock()
				}
			}()
		}
		return
	}
	go func() {
		m.actions.Lock()
		defer m.actions.Unlock()
		ctx, cancel := context.WithTimeout(m.ctx, 90*time.Second)
		defer cancel()
		if err := m.joinRoom(ctx, room.Code, false); err != nil {
			m.error(err)
		}
	}()
}

// The authenticated game bridge may expose only the exact received world.
func (m *socialManager) openTransferredWorld(header http.Header) bool {
	if header.Get("X-Sintet-Activity") != "singleplayer" {
		return false
	}
	game := m.app.service.State()
	if !game.Running || game.GameBridgeRun == "" || game.GameBridgeRun != header.Get("X-Sintet-Bridge-Run") {
		return false
	}
	m.mu.Lock()
	w := &m.worldHandoff
	dir := w.openWorld
	ready := dir != "" && w.openProfile == game.Profile && game.GameAccount == m.account &&
		m.state.Room != nil && m.state.Room.Code == w.openRoom && m.state.Room.HostEpoch == w.openEpoch && m.state.Room.Host == m.account && !m.state.WorldReady &&
		time.Now().Before(w.openUntil) && time.Since(w.checkedOpen) >= 2*time.Second
	if ready {
		w.checkedOpen = time.Now()
	}
	m.mu.Unlock()
	if !ready {
		return false
	}
	current, err := worldsync.ActiveDirectory(game.Directory)
	return err == nil && current == dir
}

func (m *socialManager) listSavedWorlds(ctx context.Context, client *identity.Client) error {
	body, err := client.WorldTransferRequest(ctx, http.MethodGet, worldTransferPath+"?worlds=1", nil)
	if err != nil {
		return err
	}
	defer body.Close()
	var result struct{ Worlds []savedLobbyWorld }
	if err := json.NewDecoder(io.LimitReader(body, 128<<10)).Decode(&result); err != nil {
		return err
	}
	m.mu.Lock()
	if m.client == client {
		m.worldHandoff.saved = result.Worlds
		m.worldHandoff.savedFor = m.account
	}
	m.mu.Unlock()
	return nil
}

func (m *socialManager) resumeSavedWorld(id string, client *identity.Client) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.state.LobbyProvider != "sintet" || m.worldHandoff.savedFor != m.account || m.state.Room != nil || m.app.service.State().Running {
		return errors.New("сначала выйди из лобби и закрой текущий Minecraft")
	}
	index := slices.IndexFunc(m.worldHandoff.saved, func(world savedLobbyWorld) bool { return world.ID == id })
	if index < 0 {
		return errors.New("нужно обновить список миров")
	}
	saved := m.worldHandoff.saved[index]
	m.worldHandoff.attempt = ""
	m.runWorldJobLocked("resume:"+id, "Подготавливаем сохранённый мир", func(ctx context.Context) error {
		return m.restoreSavedWorld(ctx, client, saved)
	})
	return nil
}

func (m *socialManager) restoreSavedWorld(ctx context.Context, client *identity.Client, saved savedLobbyWorld) error {
	if !m.app.remotePackBusy.CompareAndSwap(false, true) {
		return errors.New("дождись текущей операции со сборкой")
	}
	profile, err := m.findSavedWorldProfile(ctx, saved.Pack)
	if err != nil {
		m.app.remotePackBusy.Store(false)
		return err
	}
	path, err := m.downloadWorldCopy(ctx, client, worldTransferPath+"/world/"+saved.ID, profile.ID, saved)
	m.app.remotePackBusy.Store(false)
	if err != nil {
		return err
	}
	payload, err := json.Marshal(map[string]string{"action": "resume", "id": saved.ID, "digest": saved.Digest, "version": profile.Base, "loader": profile.Loader})
	if err != nil {
		return err
	}
	body, err := client.WorldTransferRequest(ctx, http.MethodPost, worldTransferPath, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	defer body.Close()
	var result struct{ Room *socialRoom }
	if err := json.NewDecoder(io.LimitReader(body, 16<<10)).Decode(&result); err != nil || result.Room == nil {
		return errors.New("не удалось открыть лобби сохранённого мира")
	}
	m.mu.Lock()
	if m.client != client || m.account != result.Room.Host {
		m.mu.Unlock()
		return errors.New("аккаунт изменился во время подготовки")
	}
	m.state.Room = result.Room
	m.mu.Unlock()
	return m.launchWorldCopy(result.Room, transferredWorld{Profile: profile.ID, Path: path, Digest: saved.Digest})
}

func (m *socialManager) findSavedWorldProfile(ctx context.Context, pack string) (launcher.InstalledProfile, error) {
	m.app.mu.RLock()
	mode := m.app.settings.InstanceMode
	m.app.mu.RUnlock()
	for _, info := range m.app.service.Installations() {
		if err := ctx.Err(); err != nil {
			return launcher.InstalledProfile{}, err
		}
		dir, err := m.app.service.ProfileDirectory(info.ID, mode)
		if err != nil {
			continue
		}
		scanned, err := packsync.Scan(ctx, dir, packMeta(info, ""), m.packCache())
		if err == nil && scanned.Manifest.Digest == pack {
			return info, nil
		}
	}
	return launcher.InstalledProfile{}, errors.New("нужна та же установленная сборка, на которой мир был опубликован")
}
