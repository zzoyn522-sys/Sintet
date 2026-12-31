package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"sintet/internal/sldcfg"
	"syscall"
)

func previewBrowser() string {
	for _, root := range []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles")} {
		if !filepath.IsAbs(root) {
			continue
		}
		for _, relative := range []string{"Microsoft/Edge/Application/msedge.exe", "Google/Chrome/Application/chrome.exe"} {
			path := filepath.Join(root, relative)
			if info, err := os.Stat(path); err == nil && !info.IsDir() {
				return path
			}
		}
	}
	return ""
}

func configurePreviewProcess(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
}
func previewTempProfile() (string, error) { return os.MkdirTemp("", "sintet-theme-preview-") }

func nativeThemeScreens(context.Context, sldcfg.Package) ([]byte, error) {
	return nil, errors.New("Для предпросмотра нужен Microsoft Edge или Google Chrome.")
}

func nativeThemeAvailable() bool { return false }
