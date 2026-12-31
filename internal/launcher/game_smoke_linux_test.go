package launcher

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The input is a disposable, prepopulated game directory, never a player profile.
// The caller supplies the official vanilla files and a verified JRE archive.
func TestLinuxVanillaClient(t *testing.T) {
	root := os.Getenv("SINTET_SMOKE_VANILLA")
	if root == "" {
		t.Skip("requires a disposable 1.21.1 game directory and an X display")
	}
	if !filepath.IsAbs(root) {
		t.Fatal("expected an absolute path")
	}
	if err := os.Mkdir(filepath.Join(root, ".sintet"), 0700); err != nil {
		t.Fatal("requires a fresh directory", err)
	}
	const v = "1.21.1"
	s := New(root)
	var p Profile
	if err := readJSON(filepath.Join(root, "versions", v, v+".json"), &p); err != nil {
		t.Fatal(err)
	}
	if p.ID != v || p.MainClass != "net.minecraft.client.main.Main" {
		t.Fatal("expected vanilla 1.21.1")
	}
	dest := filepath.Join(root, "runtime", "java-21")
	if err := os.MkdirAll(dest, 0700); err != nil {
		t.Fatal(err)
	}
	if err := extractJavaTar(t.Context(), os.Getenv("SINTET_TEST_JRE21"), dest); err != nil {
		t.Fatal(err)
	}
	r, err := s.plan(t.Context(), p, v)
	if err != nil {
		t.Fatal(err)
	}
	r.ID, r.Base, r.Loader = v, v, "vanilla"
	r.GameDir = filepath.Join(root, "instances", v)
	if err := os.MkdirAll(r.GameDir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := saveJSON(s.receiptPath(v), r); err != nil {
		t.Fatal(err)
	}
	t.Log("Launching vanilla", v, len(r.Files))
	if err := s.LaunchWithOptions(v, "LinuxTester", LaunchOptions{EnableGLFW: true, InterfaceLanguage: "ru", InstanceMode: "profile", MemoryMB: 1200, MinMemoryMB: 512, Width: 854, Height: 480}); err != nil {
		t.Fatal(err)
	}
	var pos int
	var started bool
	for {
		state := s.State()
		if data, err := os.ReadFile(state.Log); err == nil && len(data) > pos {
			msg := string(data[pos:])
			pos = len(data)
			if strings.Contains(string(data), "textures/atlas/gui.png") && !started {
				started = true
				t.Log("GUI_ATLAS_READY")
			}
			t.Log(msg)
		}
		if state.Error != "" {
			t.Fatal(state.Error)
		}
		if !state.Busy && !state.Running {
			break
		}
		time.Sleep(time.Second)
	}
	if !started {
		t.Fatal("client did not finish loading textures")
	}
}
