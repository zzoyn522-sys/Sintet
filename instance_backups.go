package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
	"sintet/internal/launcher"
)

type instanceBackupReport struct {
	Copied int       `json:"copied"`
	Latest time.Time `json:"latest"`
}

func (a *App) ChooseInstanceBackupDirectory() (string, error) {
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title:                "Папка резервных копий",
		CanCreateDirectories: true,
	})
}

func (a *App) OpenInstanceBackupDirectory(directory string) error {
	prefs := launcher.InstanceBackupSettings{Directory: directory, Keep: 5}
	if err := prefs.Validate(false); err != nil {
		return err
	}
	a.mu.RLock()
	root := prefs.Root(a.service.Root)
	a.mu.RUnlock()
	if err := os.MkdirAll(root, 0700); err != nil {
		return err
	}
	return exec.Command("explorer.exe", root).Start()
}

func (a *App) LastInstanceBackup(directory string) time.Time {
	prefs := launcher.InstanceBackupSettings{Directory: directory, Keep: 5}
	if prefs.Validate(false) != nil {
		return time.Time{}
	}
	a.mu.RLock()
	root := prefs.Root(a.service.Root)
	a.mu.RUnlock()
	return launcher.LastInstanceBackup(root)
}

func (a *App) RunInstanceBackup(prefs launcher.InstanceBackupSettings) (instanceBackupReport, error) {
	return a.runInstanceBackups(a.ctx, &prefs)
}

func (a *App) watchInstanceBackups(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		_, _ = a.runInstanceBackups(ctx, nil)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (a *App) runInstanceBackups(ctx context.Context, manual *launcher.InstanceBackupSettings) (instanceBackupReport, error) {
	report := instanceBackupReport{}
	if !a.contentMu.TryLock() {
		return report, errors.New("Дождись завершения текущей операции")
	}
	defer a.contentMu.Unlock()
	a.mu.RLock()
	settings, service := a.settings, a.service
	a.mu.RUnlock()

	prefs := settings.InstanceBackup
	interval := time.Duration(max(settings.WorldBackupMinutes, 15)) * time.Minute
	if manual != nil {
		prefs, interval = *manual, 0
	} else if !settings.WorldBackup {
		return report, nil
	}
	if err := prefs.Validate(true); err != nil {
		return report, err
	}
	if service.State().Running || service.State().Busy || a.workshopBusy() {
		return report, errors.New("Закрой Minecraft и дождись завершения установки")
	}

	backupRoot := prefs.Root(service.Root)
	profiles := a.Installations()
	seen := make(map[string]bool)
	var failures []error
	now := time.Now()
	for _, profile := range profiles {
		if ctx.Err() != nil {
			break
		}
		if !prefs.All && !slices.Contains(prefs.Profiles, profile.ID) {
			continue
		}
		dir, err := service.ProfileDirectory(profile.ID, settings.InstanceMode)
		if err == nil {
			dir, err = filepath.EvalSymlinks(dir)
		}
		if err == nil {
			key := strings.ToLower(dir)
			if seen[key] {
				continue
			}
			seen[key] = true
			var saved bool
			saved, err = launcher.SaveInstanceBackup(ctx, dir, backupRoot, profile, settings, prefs, interval, now)
			if saved {
				report.Copied++
			}
		}
		if err != nil {
			failures = append(failures, fmt.Errorf("%s: %w", profile.Base, err))
		}
	}
	if report.Copied > 0 {
		report.Latest = now
		runtime.EventsEmit(a.ctx, "sintet:instance-backup", report)
	}
	if manual == nil {
		if len(failures) != 0 {
			runtime.EventsEmit(a.ctx, "sintet:instance-backup-error", "Не удалось создать некоторые резервные копии")
		}
	} else if report.Copied == 0 && len(failures) == 0 && ctx.Err() == nil {
		return report, errors.New("В выбранных сборках нет файлов для копирования")
	}
	return report, errors.Join(append(failures, ctx.Err())...)
}
