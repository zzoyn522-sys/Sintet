package discordpresence

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLinuxDiscordHandlerFixture(t *testing.T) {
	dir := t.TempDir()
	id := "1573056089828630652"
	exe := filepath.Join(dir, "App With 100%", "sintet")
	name, e := writeDiscordEntry(dir, id, exe)
	if e != nil {
		t.Fatal(e)
	}
	p := filepath.Join(dir, "applications", name)
	b, e := os.ReadFile(p)
	if e != nil {
		t.Fatal(e)
	}
	if !strings.Contains(string(b), "100%%") || strings.Contains(string(b), "%u") || !strings.Contains(string(b), "--discord-launch\n") || !strings.Contains(string(b), "x-scheme-handler/discord-"+id+";") {
		t.Fatal(string(b))
	}
	if _, e = writeDiscordEntry(dir, id, exe); e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(p, []byte("[Desktop Entry]\nName=Foreign\n"), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e = writeDiscordEntry(dir, id, exe); e == nil {
		t.Fatal("foreign file replaced")
	}
	if _, e = discordEntry(id, "/tmp/evil\nExec=other"); e == nil {
		t.Fatal("invalid entry accepted")
	}
	if _, e = discordEntry("not-number", exe); e == nil {
		t.Fatal("invalid id accepted")
	}
}
