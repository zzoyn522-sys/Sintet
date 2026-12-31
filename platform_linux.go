package main

import (
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	"golang.org/x/sys/unix"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const folderOpener = "xdg-open"

func documentsFolder() string {
	if dir := os.Getenv("XDG_DATA_HOME"); filepath.IsAbs(dir) {
		return dir
	}
	home, err := os.UserHomeDir()
	if err != nil || !filepath.IsAbs(home) {
		panic("Не определена домашняя папка Linux")
	}
	return filepath.Join(home, ".local", "share")
}
func systemMemoryMB() int {
	var info unix.Sysinfo_t
	if unix.Sysinfo(&info) != nil {
		return 4096
	}
	return int(uint64(info.Totalram) * uint64(info.Unit) / (1024 * 1024))
}
func supportsRoundedWindow() bool                        { return false }
func launcherBackground() (string, windows.BackdropType) { return "", windows.None }
func moveScreenshot(root *os.Root, from, to string) error {
	// Both paths were validated by the gallery. Do not replace existing files.
	return unix.Renameat2(unix.AT_FDCWD, filepath.Join(root.Name(), from), unix.AT_FDCWD, filepath.Join(root.Name(), to), unix.RENAME_NOREPLACE)
}
func openScreenshotPath(path string) error { return exec.Command("xdg-open", path).Run() }

func updateHealthMarkerFromArgs([]string) string { return "" }

const importReparsePoint = 1

func importAttributes(path string) (uint32, error) {
	stat, err := os.Lstat(path)
	if err != nil {
		return 0, err
	}
	if !stat.IsDir() && !stat.Mode().IsRegular() {
		return importReparsePoint, nil
	}
	return 0, nil
}
func pathWithin(root, path string) bool {
	if !filepath.IsAbs(root) || !filepath.IsAbs(path) {
		return false
	}
	rel, err := filepath.Rel(root, path)
	return err == nil && filepath.IsLocal(rel) && !strings.ContainsRune(rel, 0)
}
func safeImportDir(path string) bool {
	if !filepath.IsAbs(path) {
		return false
	}
	for path = filepath.Clean(path); ; path = filepath.Dir(path) {
		stat, err := os.Lstat(path)
		if err != nil || !stat.IsDir() {
			return false
		}
		if filepath.Dir(path) == path {
			return true
		}
	}
}
func regularImportFile(path string) bool {
	stat, err := os.Lstat(path)
	return err == nil && stat.Mode().IsRegular() && safeImportDir(filepath.Dir(path))
}
