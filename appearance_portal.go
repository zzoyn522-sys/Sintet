package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"image/jpeg"
	"net/http"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"sintet/internal/accountfiles"
	"sintet/internal/identity"
	"sintet/internal/sldcfg"
)

func (a *App) ThemePortalAvailable() bool { return true }

func (a *App) ThemePortalIsLocal() bool { return identity.ThemePortalIsLocal() }

func (a *App) themePortalAccount() (*identity.Client, string, error) {
	a.authMu.Lock()
	slot := a.profiles.find(a.profiles.active)
	a.authMu.Unlock()
	if slot == nil || slot.sintet == nil {
		return nil, "", errors.New("Войди в Sintet ID для синхронизации.")
	}
	client := slot.sintet
	account := client.SavedAccount()
	if account == nil {
		return nil, "", errors.New("Войди в Sintet ID для синхронизации.")
	}
	return client, account.ID, nil
}

func (a *App) themePortalRequest(method, id string, data []byte, draft bool) ([]byte, error) {
	client, account, err := a.themePortalAccount()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(a.ctx, 15*time.Second)
	defer cancel()
	return client.ThemeLibrary(ctx, account, method, id, data, draft)
}

func (a *App) PortalThemes() ([]identity.SavedTheme, error) {
	data, err := a.themePortalRequest(http.MethodGet, "", nil, false)
	if err != nil {
		return nil, err
	}
	var response struct {
		Themes []identity.SavedTheme `json:"themes"`
	}
	if err = json.Unmarshal(data, &response); err != nil {
		return nil, errors.New("Некорректный ответ кабинета.")
	}
	for _, item := range response.Themes {
		if !themePackageID.MatchString(item.ID) {
			return nil, errors.New("Некорректный ответ кабинета.")
		}
	}
	return response.Themes, nil
}

func (a *App) ImportPortalTheme(id string) error {
	if !themePackageID.MatchString(id) {
		return errors.New("Оформление не найдено.")
	}
	data, err := a.themePortalRequest(http.MethodGet, id, nil, false)
	if err != nil {
		return err
	}
	if fmt.Sprintf("%x", sha256.Sum256(data)) != id {
		return errors.New("Файл оформления изменился.")
	}
	return a.importTheme(data)
}

func (a *App) PublishPortalTheme(index int) error {
	if runtime.GOOS == "linux" {
		if !linuxThemePublishSupported() {
			return errors.New("Публикация тем недоступна в этой графической сессии Linux. Просмотр, импорт и экспорт тем доступны.")
		}
		return a.publishPortalThemeNative(index)
	}
	data, err := a.themeForSharing(index, nil)
	if err != nil {
		return err
	}
	client, account, err := a.themePortalAccount()
	if err != nil {
		return err
	}
	pack, err := sldcfg.Open(data, sldcfg.TrustedKey())
	if err != nil {
		return err
	}
	capture, cancel := context.WithTimeout(a.ctx, 25*time.Second)
	defer cancel()
	previews, err := captureThemePreviews(capture, pack)
	if err != nil {
		return fmt.Errorf("Не удалось создать снимки оформления: %w", err)
	}
	upload, stop := context.WithTimeout(a.ctx, 35*time.Second)
	defer stop()
	id := fmt.Sprintf("%x", sha256.Sum256(data))
	if err = client.UploadThemePackage(upload, account, id, data); err != nil {
		return err
	}
	return client.UploadThemePreviews(upload, account, id, currentReleaseNumber(), previews)
}

// Only the real native renderer is made available after verification. Headless sessions
// cannot publish. The Chromium path remains for existing Windows releases.
func linuxThemePublishSupported() bool { return runtime.GOOS == "linux" && nativeThemeAvailable() }

// Capture the exact local snapshot before the first signing/upload HTTP request. Even a
// malformed theme or unavailable renderer must not leave a draft/package on the server.
func (a *App) publishPortalThemeNative(index int) error {
	client, account, err := a.themePortalAccount()
	if err != nil {
		return err
	}
	var pack sldcfg.Package
	var slot AppearanceSlot
	var draft []byte
	data, err := a.signedTheme(index, nil)
	if errors.Is(err, errUnsignedTheme) {
		index, slot, draft, err = a.appearanceDraft(index, nil)
		if err != nil {
			return err
		}
		pack, err = sldcfg.OpenDraft(draft)
	} else if err == nil {
		pack, err = sldcfg.Open(data, sldcfg.TrustedKey())
	}
	if err != nil {
		return err
	}
	return captureThemeBeforePublish(a.ctx, pack, captureThemePreviews, func(previews []byte) error {
		sameAccount := func() error {
			now, who, e := a.themePortalAccount()
			if e != nil || now != client || who != account {
				return errors.New("Аккаунт Sintet изменился. Повторите публикацию.")
			}
			return nil
		}
		if err = sameAccount(); err != nil {
			return err
		}
		if len(draft) > 0 {
			sign, stop := context.WithTimeout(a.ctx, 15*time.Second)
			data, err = client.ThemeLibrary(sign, account, http.MethodPost, "", draft, true)
			stop()
			if err != nil {
				return themeDraftSharingError(draft, err)
			}
			if err = sameAccount(); err != nil {
				return err
			}
			if err = a.validateSignedThemeDraft(index, slot, draft, data); err != nil {
				return err
			}
		}
		if err = sameAccount(); err != nil {
			return err
		}
		upload, stop := context.WithTimeout(a.ctx, 35*time.Second)
		defer stop()
		id := fmt.Sprintf("%x", sha256.Sum256(data))
		if err = client.UploadThemePackage(upload, account, id, data); err != nil {
			return err
		}
		if err = client.UploadThemePreviews(upload, account, id, currentReleaseNumber(), previews); err != nil {
			return fmt.Errorf("Оформление сохранено, но сервер не подтвердил снимки: %w", err)
		}
		return nil
	})
}

// Every native publication goes through this preflight. A capture failure cannot run the
// callback that signs or uploads, and a caller can test the sequencing without a portal.
func captureThemeBeforePublish(ctx context.Context, pack sldcfg.Package, capture func(context.Context, sldcfg.Package) ([]byte, error), publish func([]byte) error) error {
	captureCtx, cancel := context.WithTimeout(ctx, 48*time.Second)
	previews, err := capture(captureCtx, pack)
	cancel()
	if err != nil {
		return fmt.Errorf("Не удалось создать снимки оформления: %w", err)
	}
	if err = validatePortalThemePreviews(previews); err != nil {
		return err
	}
	return publish(previews)
}

// Check the upload wire format independently of the renderer. Exactly three unique JPEGs,
// each 1100×700 and at most 512 KiB; missing/trailing frames never reach the publication API.
func validatePortalThemePreviews(data []byte) error {
	seen := map[[32]byte]bool{}
	for _, name := range themePreviewScreens {
		if len(data) < 4 {
			return fmt.Errorf("missing theme preview: %s", name)
		}
		n := int(binary.BigEndian.Uint32(data))
		data = data[4:]
		if n < 1 || n > 512<<10 || len(data) < n {
			return fmt.Errorf("invalid theme preview size: %s", name)
		}
		frame := data[:n]
		data = data[n:]
		cfg, err := jpeg.DecodeConfig(bytes.NewReader(frame))
		digest := sha256.Sum256(frame)
		if err != nil || cfg.Width != windowWidth || cfg.Height != windowHeight || seen[digest] {
			return fmt.Errorf("invalid or duplicate theme preview: %s", name)
		}
		seen[digest] = true
	}
	if len(data) != 0 {
		return errors.New("extra theme preview bytes")
	}
	return nil
}
func (a *App) themeForSharing(index int, current *Appearance) ([]byte, error) {
	data, err := a.signedTheme(index, current)
	if !errors.Is(err, errUnsignedTheme) {
		return data, err
	}
	index, slot, draft, err := a.appearanceDraft(index, current)
	if err != nil {
		return nil, err
	}
	data, err = a.themePortalRequest(http.MethodPost, "", draft, true)
	if err != nil {
		return nil, themeDraftSharingError(draft, err)
	}
	if err = a.validateSignedThemeDraft(index, slot, draft, data); err != nil {
		return nil, err
	}
	return data, nil
}

func (a *App) validateSignedThemeDraft(index int, slot AppearanceSlot, draft, data []byte) error {
	pack, err := sldcfg.Open(data, sldcfg.TrustedKey())
	if err != nil {
		return err
	}
	signedDraft, err := sldcfg.MarshalDraft(pack)
	if err != nil {
		return err
	}
	if !bytes.Equal(signedDraft, draft) {
		return errors.New("Сервис вернул другое оформление.")
	}
	a.appearanceMu.Lock()
	defer a.appearanceMu.Unlock()
	if index >= 0 && index < len(a.appearanceSlots) && a.appearanceSlots[index] == slot {
		id := fmt.Sprintf("%x", sha256.Sum256(data))
		if err = accountfiles.Write(a.packagePath(id), data); err != nil {
			return err
		}
		defer a.removeUnusedThemePackage(id)
		slots := a.copyAppearanceSlots()
		slots[index].Package = id
		slots[index].Draft = ""
		if err = a.commitAppearance(a.appearance, slots, a.appearanceActive); err != nil {
			return err
		}
	}
	return nil
}

var errMascotThemeSharing = errors.New("Сервер не принял формат темы с маскотом. Локальное оформление не изменено.")

func themeDraftSharingError(draft []byte, err error) error {
	if err == nil {
		return nil
	}
	switch err.Error() {
	case "Оформление не прошло проверку формата или ресурсов.", "Файл .sldcfg повреждён или не поддерживается.":
		if pack, decodeErr := sldcfg.OpenDraft(draft); decodeErr == nil && pack.FormatVersion >= 19 {
			return errMascotThemeSharing
		}
	}
	return err
}

func (a *App) appearanceDraft(index int, current *Appearance) (int, AppearanceSlot, []byte, error) {
	a.appearanceMu.Lock()
	defer a.appearanceMu.Unlock()
	slot := AppearanceSlot{Name: "Оформление Sintet", CreatorVersion: currentReleaseNumber()}
	if current != nil {
		index = a.appearanceActive - 1
	}
	if index >= 0 && index < len(a.appearanceSlots) && a.appearanceSlots[index].Name != "" {
		slot = a.appearanceSlots[index]
	} else if current == nil {
		return index, AppearanceSlot{}, nil, errors.New("Оформление не найдено.")
	}
	if current != nil {
		if slot.Settings != *current {
			slot.CreatorVersion = currentReleaseNumber()
		}
		slot.Settings = *current
	}
	settings := slot.Settings
	if settings.Font != "custom" {
		settings.FontFile = ""
	}
	if !settings.Valid() {
		return index, slot, nil, errors.New("Некорректные настройки оформления.")
	}
	if err := a.checkAppearanceAssets(settings); err != nil {
		return index, slot, nil, err
	}
	p := sldcfg.Package{Name: slot.Name, Settings: settings, CreatorVersion: slot.CreatorVersion}
	p.Settings.Background, p.Settings.FontFile = "", ""
	if name := settings.MascotFile; name != "" {
		p.Settings.MascotFile = ""
		var err error
		p.Mascot, err = readLimitedFile(filepath.Join(a.backgroundDir, name), sldcfg.MaxMascot)
		if err != nil {
			return index, slot, nil, err
		}
	}
	if name := settings.FontFile; name != "" {
		if filepath.Ext(name) != ".ttf" {
			return index, slot, nil, errors.New("Для подписи выбери шрифт TrueType (.ttf).")
		}
		var err error
		p.Font, err = readLimitedFile(filepath.Join(a.backgroundDir, name), sldcfg.MaxFont)
		if err != nil {
			return index, slot, nil, err
		}
	}
	if cachedAvatarName.MatchString(slot.Icon) {
		source, err := readLimitedFile(filepath.Join(a.themeIconsDir(), slot.Icon), sldcfg.MaxIcon)
		if err != nil {
			return index, slot, nil, err
		}
		p.Icon, err = sldcfg.PreparePNG(source, true)
		if err != nil {
			return index, slot, nil, err
		}
	}
	data, err := sldcfg.MarshalDraft(p)
	if err != nil {
		return index, slot, nil, err
	}
	// Keep the request under the signing endpoint's body limit, including the font and icon.
	const maxHostedDraft = 4 << 20
	remaining := maxHostedDraft - len(data)
	if remaining <= 0 {
		return index, slot, nil, errors.New("Оформление слишком велико для экспорта. Уменьши размер файла маскота, шрифта или иконки.")
	}
	if name := settings.Background; name != "" {
		ext := strings.ToLower(filepath.Ext(name))
		if ext == ".mp4" || ext == ".webm" {
			return index, slot, nil, errors.New("В выбранном оформлении сохранён видеофон. Для экспорта в .sldcfg выбери изображение.")
		}
		source, err := readLimitedFile(filepath.Join(a.backgroundDir, name), sldcfg.MaxBackgroundSource)
		if err != nil {
			return index, slot, nil, err
		}
		p.Background, err = sldcfg.PrepareBackgroundPNG(source, remaining)
		if err != nil {
			return index, slot, nil, err
		}
		data, err = sldcfg.MarshalDraft(p)
	}
	return index, slot, data, err
}
