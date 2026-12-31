package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"sintet/internal/accountfiles"
	"sintet/internal/identity"
)

func normalizedUpdateChannel(channel string) string {
	switch channel {
	case "official", "stable":
		return "stable"
	case "beta", "test", "dev":
		return channel
	}
	return ""
}

func runningUpdateChannel() string {
	if channel := normalizedUpdateChannel(launcherChannel); channel != "" {
		return channel
	}
	return "stable"
}

func accountUpdateChannelPath(root, key string) string {
	if storedProfileKey.MatchString(key) || key == "legacy-sintet" {
		return filepath.Join(root, "accounts", key+".update-channel")
	}
	return ""
}

func selectedUpdateChannel(root, key string) string {
	if root == "" {
		return runningUpdateChannel()
	}
	legacyOfficial := false
	if path := accountUpdateChannelPath(root, key); path != "" {
		if raw, err := os.ReadFile(path); err == nil {
			if string(raw) == "test" || string(raw) == "dev" {
				return string(raw)
			}
			legacyOfficial = string(raw) == "official"
		}
	}
	if raw, err := os.ReadFile(filepath.Join(root, "public-update-channel")); err == nil {
		if channel := normalizedUpdateChannel(string(raw)); channel == "stable" || channel == "beta" {
			return channel
		}
	}
	if legacyOfficial {
		return "stable"
	}
	return runningUpdateChannel()
}

func updateRoster() *profileRoster {
	root := filepath.Join(documentsFolder(), "Sintet")
	if previewDataDirectory != "" {
		root = previewDataDirectory
	}
	base := os.Getenv("SINTET_ID_URL")
	if base == "" {
		base = defaultIdentityURL
	}
	return newProfileRoster(root, base)
}

func (a *App) updateAccount() (*identity.Client, string, string) {
	a.authMu.Lock()
	defer a.authMu.Unlock()
	if a.profiles != nil {
		if slot := a.profiles.find(a.profiles.active); slot != nil {
			return slot.sintet, a.profiles.root, slot.Key
		}
		return nil, a.profiles.root, ""
	}
	return nil, "", ""
}

func (a *App) SetOfficialUpdates(official bool) error {
	if official {
		return a.SetUpdateChannel("stable")
	}
	return a.SetUpdateChannel("test")
}

func (a *App) SetUpdateChannel(channel string) error {
	if runtime.GOOS == "linux" {
		return a.setLinuxUpdateChannel(channel)
	}
	if a.updates != nil {
		a.updates.selectionMu.Lock()
		defer a.updates.selectionMu.Unlock()
		if a.updates.view().Downloading {
			return errors.New("Дождитесь завершения установки обновления")
		}
	}
	channel = normalizedUpdateChannel(channel)
	if channel == "" {
		return errors.New("Недопустимый канал обновлений")
	}
	client, root, key := a.updateAccount()
	if root == "" || launcherChannel == "dev" {
		return errors.New("Настройки обновлений недоступны")
	}
	path := accountUpdateChannelPath(root, key)
	if channel == "test" || channel == "dev" {
		if client == nil || path == "" {
			return errors.New("Для этого канала нужен бейдж тестировщика Sintet ID")
		}
		ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
		defer cancel()
		var offer identity.LauncherUpdateOffer
		var err error
		if channel == "dev" {
			offer, err = client.DevUpdateOffer(ctx)
		} else {
			offer, err = client.UpdateOfferDetails(ctx)
		}
		if err != nil {
			return err
		}
		if !offer.Tester {
			return errors.New("Для этого канала нужен бейдж тестировщика Sintet ID")
		}
	}
	active, activeRoot, activeKey := a.updateAccount()
	if active != client || activeRoot != root || activeKey != key {
		return errors.New("Аккаунт изменился. Повторите действие")
	}
	if a.updates != nil && channel != "beta" {
		defer func() {
			if selectedUpdateChannel(root, key) == channel {
				a.updates.mu.Lock()
				defer a.updates.mu.Unlock()
				a.updates.clearBetaRollbackLocked()
			}
		}()
	}
	if channel == "test" || channel == "dev" {
		return accountfiles.Write(path, []byte(channel))
	}
	if err := accountfiles.Write(filepath.Join(root, "public-update-channel"), []byte(channel)); err != nil {
		return err
	}
	if path != "" {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return nil
}

// Invoked by the visible prelaunch updater. Only a signed public manifest leaves
// this process; DPAPI credentials never enter arguments, files or the WPF UI.
func writeScopedUpdateOffer(destination string) error {
	roster := updateRoster()
	slot := roster.find(roster.active)
	if slot == nil || slot.Provider != "sintet" || slot.sintet == nil || selectedUpdateChannel(roster.root, slot.Key) != "test" {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	offer, err := slot.sintet.UpdateOfferDetails(ctx)
	if err != nil {
		return err
	}
	if !offer.Tester || len(offer.Release) == 0 || string(offer.Release) == "null" {
		return nil
	}
	if parsed, verifyErr := parseSignedUpdate(offer.Release); verifyErr != nil || parsed.releaseChannel() != "test" {
		return errors.New("Некорректный манифест TEST")
	}
	return accountfiles.Write(destination, offer.Release)
}
