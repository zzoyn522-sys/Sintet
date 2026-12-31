package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

func previewBrowser() string {
	for _, name := range []string{"google-chrome-stable", "google-chrome", "chromium", "chromium-browser", "microsoft-edge"} {
		if p, err := exec.LookPath(name); err == nil && filepath.IsAbs(p) {
			return p
		}
	}
	return ""
}
func configurePreviewProcess(cmd *exec.Cmd) {}
func previewTempProfile() (string, error) {
	// Confined browser wrappers cannot see host /tmp. Choose their writable user data dir if installed.
	browser := previewBrowser()
	home, e := os.UserHomeDir()
	if e == nil && (filepath.Base(browser) == "chromium" || filepath.Base(browser) == "chromium-browser") {
		if _, e := os.Stat("/snap/chromium/current"); e == nil {
			dir := filepath.Join(home, "snap", "chromium", "common")
			if e = os.MkdirAll(dir, 0700); e == nil {
				return os.MkdirTemp(dir, "sintet-preview-")
			}
		}
	}
	return os.MkdirTemp("", "sintet-theme-preview-")
}

// Recheck on opening relevant controls so optional desktop components can arrive later.
func (a *App) LinuxDesktopCapabilities() map[string]bool {
	on := false
	if a.tray != nil && a.tray.conn != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 650*time.Millisecond)
		on = hasColorPortal(ctx, a.tray.conn)
		cancel()
	}
	return map[string]bool{"tray": a.tray.available(), "colorPicker": on, "themePublish": linuxThemePublishSupported()}
}
