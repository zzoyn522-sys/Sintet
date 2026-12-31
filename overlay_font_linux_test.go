package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"sintet/internal/launcher"
)

func TestLinuxOverlayFontUsesBundledInterAndRespectsOptOut(t *testing.T) {
	root := t.TempDir()
	app := &App{appearance: defaultAppearance(), profiles: &profileRoster{root: root}, backgroundDir: filepath.Join(root, "Backgrounds")}
	defaults := launcher.DefaultSettings(filepath.Join(root, "Minecraft"))
	if !defaults.ApplyOverlayFont {
		t.Fatal("new Linux settings do not inherit the same Inter font as Windows")
	}
	if path := app.overlayFontPath(false); path != "" {
		t.Fatalf("disabled font override returned %q", path)
	}
	want, err := assets.ReadFile("frontend/assets/fonts/Inter-SemiBold.ttf")
	if err != nil {
		t.Fatal(err)
	}
	path := app.overlayFontPath(defaults.ApplyOverlayFont)
	if data, err := os.ReadFile(path); err != nil || !bytes.Equal(data, want) {
		t.Fatalf("failed to extract the bundled OFL Inter font: %v", err)
	}
	env := strings.Join(overlayHelperEnv("style", path, "ru"), "\n")
	if !strings.Contains(env, "SINTET_OVERLAY_FONT="+path) {
		t.Fatal("native preview did not receive bundled font path")
	}
	if err := os.WriteFile(path, []byte("damaged cache"), 0600); err != nil {
		t.Fatal(err)
	}
	if repaired := app.overlayFontPath(true); repaired != path {
		t.Fatalf("unexpected repaired path %q", repaired)
	}
	if data, err := os.ReadFile(path); err != nil || !bytes.Equal(data, want) {
		t.Fatalf("bundled font cache was not repaired: %v", err)
	}
	if err := os.MkdirAll(app.backgroundDir, 0700); err != nil {
		t.Fatal(err)
	}
	// A supplied native font still takes priority over the default.
	app.appearance.Font = "custom"
	app.appearance.FontFile = strings.Repeat("a", 32) + ".ttf"
	custom := filepath.Join(app.backgroundDir, app.appearance.FontFile)
	if err := os.WriteFile(custom, want, 0600); err != nil {
		t.Fatal(err)
	}
	if got := app.overlayFontPath(true); got != custom {
		t.Fatalf("custom font was replaced by default: %q", got)
	}
	if got := app.overlayFontPath(false); got != "" {
		t.Fatal("custom font ignored explicit disabled setting")
	}
}
