package discordpresence

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sintet/internal/accountfiles"
	"strings"
	"time"
	"unicode"
)

// The Linux handler starts Sintet without the untrusted URL in argv. Discord sends the
// join secret over its IPC connection, just as for the Windows --discord-launch handler.
const handlerOwner = "X-Sintet-Managed=discord-launch-v1"

func discordEntry(id, exe string) ([]byte, error) {
	if !ValidApplicationID(id) || !filepath.IsAbs(exe) || strings.IndexFunc(exe, unicode.IsControl) >= 0 {
		return nil, errors.New("invalid Discord handler path or application id")
	}
	// First quote literal Exec arguments; then escape the key-file value itself.
	arg := strings.NewReplacer("\\", "\\\\", "\"", "\\\"", "`", "\\`", "$", "\\$", "%", "%%").Replace(exe)
	arg = strings.ReplaceAll(arg, "\\", "\\\\")
	return []byte("[Desktop Entry]\nType=Application\nName=Sintet Discord Lobby\nNoDisplay=true\nTerminal=false\n" + handlerOwner + "\nExec=\"" + arg + "\" --discord-launch\nMimeType=x-scheme-handler/discord-" + id + ";\n"), nil
}
func writeDiscordEntry(data, id, exe string) (string, error) {
	content, err := discordEntry(id, exe)
	if err != nil {
		return "", err
	}
	if !filepath.IsAbs(data) {
		return "", errors.New("invalid data directory")
	}
	name := "sintet-discord-" + id + ".desktop"
	path := filepath.Join(data, "applications", name)
	if info, e := os.Lstat(path); e == nil {
		if !info.Mode().IsRegular() || info.Size() > 64<<10 {
			return "", errors.New("existing Discord desktop entry is not managed by Sintet")
		}
		b, e := os.ReadFile(path)
		if e != nil {
			return "", e
		}
		if bytes.Equal(b, content) {
			return name, nil
		}
		if !strings.Contains(string(b), "\n"+handlerOwner+"\n") {
			return "", errors.New("existing Discord desktop entry belongs to another application")
		}
	} else if !errors.Is(e, os.ErrNotExist) {
		return "", e
	}
	if err = accountfiles.Write(path, content); err != nil {
		return "", err
	}
	return name, nil
}
func RegisterLaunch(id string) error {
	exe, e := os.Executable()
	if e != nil {
		return e
	}
	data := os.Getenv("XDG_DATA_HOME")
	if !filepath.IsAbs(data) {
		h, e := os.UserHomeDir()
		if e != nil {
			return e
		}
		data = filepath.Join(h, ".local", "share")
	}
	name, e := writeDiscordEntry(data, id, exe)
	if e != nil {
		return e
	}
	tool, e := exec.LookPath("xdg-mime")
	if e != nil {
		return errors.New("xdg-mime not installed: Discord launch handler entry created, default not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	mime := "x-scheme-handler/discord-" + id
	b, e := exec.CommandContext(ctx, tool, "query", "default", mime).Output()
	if e != nil {
		return fmt.Errorf("query Discord scheme handler: %w", e)
	}
	if current := strings.TrimSpace(string(b)); current != "" {
		return nil
	} // Never displace an existing user choice.
	if e = exec.CommandContext(ctx, tool, "default", name, mime).Run(); e != nil {
		return fmt.Errorf("register Discord scheme handler: %w", e)
	}
	return nil
}
