package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLinuxUserData(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_DATA_HOME", "relative")
	if documentsFolder() != filepath.Join(home, ".local", "share") {
		t.Fatal(documentsFolder())
	}
	root := filepath.Join(home, "data folder")
	t.Setenv("XDG_DATA_HOME", root)
	if documentsFolder() != root {
		t.Fatal(documentsFolder())
	}
}

func TestLinuxScreenshotConflict(t *testing.T) {
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	for _, name := range []string{"a.png", "b.png"} {
		if err := root.WriteFile(name, []byte(name), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if moveScreenshot(root, "a.png", "b.png") == nil {
		t.Fatal("overwrote an existing screenshot")
	}
	if err := moveScreenshot(root, "a.png", "c.png"); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{"b.png": "b.png", "c.png": "a.png"} {
		if got, err := root.ReadFile(name); err != nil || string(got) != want {
			t.Fatalf("%s: %q %v", name, got, err)
		}
	}
}

func TestLinuxUpdateGuards(t *testing.T) {
	a := &App{}
	if a.InstallUpdate() == nil || a.ReturnToOfficialVersion() == nil {
		t.Fatal("Windows updater available")
	}
	if a.LauncherBuildInfo().Label != a.LauncherDisplayVersion() {
		t.Fatal("inconsistent Linux label")
	}
}

func TestLinuxUsesStandardAppearance(t *testing.T) {
	if mode, _ := launcherBackground(); mode != "" {
		t.Fatalf("background experiment %q hides custom media and disables waves", mode)
	}
}
