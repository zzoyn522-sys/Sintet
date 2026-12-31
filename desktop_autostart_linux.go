package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"

	"sintet/internal/linuxupdate"
)

const linuxAutostartMark = "X-Sintet-Managed=true"

func configureAutostart(enabled bool) error {
	config, err := os.UserConfigDir()
	if err != nil || !filepath.IsAbs(config) {
		return errors.New("Не удалось определить каталог настроек XDG")
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if enabled {
		exe, _ = linuxAutostartTarget(linuxStoreRoot(), exe)
	}
	return writeLinuxAutostart(config, exe, enabled)
}

// A verified managed release must launch through the stable pointer. Portable
// copies still start exactly the executable the user selected.
func linuxAutostartTarget(root, exe string) (string, bool) {
	if _, err := linuxupdate.OpenStore(root, exe); err == nil {
		return filepath.Join(root, "current", "sintet"), true
	}
	return exe, false
}

func linuxAutostartEntry(exe string) (string, error) {
	path, err := linuxDesktopExec(exe)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("[Desktop Entry]\nType=Application\nName=Sintet Launcher\nExec=%s --startup\nTerminal=false\nX-GNOME-Autostart-enabled=true\n%s\n", path, linuxAutostartMark), nil
}

var managedAutostartRelease = regexp.MustCompile(`^(?:0|[1-9][0-9]{0,8})\.(?:0|[1-9][0-9]{0,8})\.(?:0|[1-9][0-9]{0,8})-(?:alpha|test)[1-9][0-9]{0,8}-[a-f0-9]{12}$`)

func safeOwnedAutostart(info os.FileInfo) bool {
	if info == nil || info.Mode().Perm()&0022 != 0 {
		return false
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	return ok && stat.Uid == uint32(os.Geteuid())
}

// Only repair an existing, unchanged entry written by this launcher for a
// release under the verified store. Respect missing entries and user edits.
func repairLinuxAutostart(config, root, exe string) error {
	if !filepath.IsAbs(config) {
		return nil
	}
	dir := filepath.Join(config, "autostart")
	for _, path := range []string{config, dir} {
		info, err := os.Lstat(path)
		if err != nil || !info.IsDir() || !safeOwnedAutostart(info) {
			return nil
		}
	}
	entry := filepath.Join(dir, "sintet-launcher.desktop")
	info, err := os.Lstat(entry)
	if err != nil || !info.Mode().IsRegular() || !safeOwnedAutostart(info) || info.Size() > 64<<10 || info.Sys().(*syscall.Stat_t).Nlink != 1 {
		return nil
	}
	b, err := os.ReadFile(entry)
	if err != nil || !strings.Contains(string(b), "\n"+linuxAutostartMark+"\n") {
		return nil
	}
	target, managed := linuxAutostartTarget(root, exe)
	if !managed {
		return nil
	}
	wanted, err := linuxAutostartEntry(target)
	if err != nil || string(b) == wanted {
		return err
	}
	resolved, err := filepath.EvalSymlinks(root)
	if err != nil {
		return err
	}
	entries, err := os.ReadDir(filepath.Join(resolved, "releases"))
	if err != nil {
		return err
	}
	for _, release := range entries {
		if !release.IsDir() || !managedAutostartRelease.MatchString(release.Name()) {
			continue
		}
		for _, base := range []string{root, resolved} {
			old, err := linuxAutostartEntry(filepath.Join(base, "releases", release.Name(), "sintet"))
			if err != nil || string(b) != old {
				continue
			}
			// Recheck identity/content before replacing, never follow a substituted link.
			current, err := os.Lstat(entry)
			if err != nil || !os.SameFile(info, current) || !current.Mode().IsRegular() || !safeOwnedAutostart(current) {
				return nil
			}
			latest, err := os.ReadFile(entry)
			if err != nil || string(latest) != old {
				return nil
			}
			return writeLinuxAutostart(config, target, true)
		}
	}
	return nil
}

func refreshManagedAutostart(enabled bool) {
	if !enabled {
		return
	}
	config, err := os.UserConfigDir()
	if err != nil {
		return
	}
	exe, err := os.Executable()
	if err == nil {
		_ = repairLinuxAutostart(config, linuxStoreRoot(), exe)
	}
}

func linuxDesktopExec(path string) (string, error) {
	if !filepath.IsAbs(path) || strings.ContainsAny(path, "\r\n\x00") {
		return "", errors.New("Недопустимый путь к Sintet")
	}
	// Desktop Entry format unescapes string values once before parsing Exec quoting.
	v := strings.NewReplacer("\\", "\\\\", "\"", "\\\"", "`", "\\`", "$", "\\$", "%", "%%").Replace(path)
	return "\"" + strings.ReplaceAll(v, "\\", "\\\\") + "\"", nil
}

func writeLinuxAutostart(config, exe string, enabled bool) error {
	dir := filepath.Join(config, "autostart")
	dest := filepath.Join(dir, "sintet-launcher.desktop")
	if !filepath.IsAbs(config) {
		return errors.New("XDG_CONFIG_HOME должен быть абсолютным путём")
	}
	if st, e := os.Lstat(dest); e == nil {
		if !st.Mode().IsRegular() || st.Size() > 64<<10 {
			return errors.New("Запись автозапуска Sintet не принадлежит лаунчеру")
		}
		b, e := os.ReadFile(dest)
		if e != nil {
			return e
		}
		if !strings.Contains("\n"+string(b)+"\n", "\n"+linuxAutostartMark+"\n") {
			return errors.New("Не изменяю пользовательскую запись автозапуска")
		}
		if !enabled {
			return os.Remove(dest)
		}
	} else if !os.IsNotExist(e) {
		return e
	} else if !enabled {
		return nil
	}
	body, err := linuxAutostartEntry(exe)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, ".sintet-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, err = file.WriteString(body)
	closeErr := file.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(file.Name(), dest)
}
