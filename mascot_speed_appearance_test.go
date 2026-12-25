package main

import (
	"os"
	"path/filepath"
	"testing"

	"sintet/internal/sldcfg"
)

func TestMascotAnimationSpeedsSavedPerTheme(t *testing.T) {
	dir := t.TempDir()
	app := &App{appearance: defaultAppearance(), appearancePath: filepath.Join(dir, "appearance.json"), backgroundDir: filepath.Join(dir, "Backgrounds"), appearanceSlots: make([]AppearanceSlot, initialAppearanceSlots)}
	first := defaultAppearance()
	first.HomeMascot = "pig"
	first.MascotAnimationSpeeds = sldcfg.MascotAnimationSpeeds{Idle: 70, Braindance: 190, Spin: 140, Walk: 80, Hop: 100, Float: 100, Look: 100, Stretch: 100}
	second := defaultAppearance()
	second.HomeMascot = "alex"
	second.MascotAnimationSpeeds = sldcfg.MascotAnimationSpeeds{Idle: 110, Braindance: 90, Spin: 100, Walk: 200, Hop: 100, Float: 100, Look: 100, Stretch: 100}
	if err := app.SaveAppearanceSlot(0, "One", first); err != nil {
		t.Fatal(err)
	}
	if err := app.SaveAppearanceSlot(1, "Two", second); err != nil {
		t.Fatal(err)
	}
	for i, want := range []Appearance{first, second} {
		if err := app.SetActiveAppearanceSlot(i); err != nil {
			t.Fatal(err)
		}
		lib := readAppearanceLibrary(app.appearancePath)
		if lib.Current != want || lib.ActiveSlot != i+1 {
			t.Fatalf("Theme %d lost preferences: %+v", i, lib.Current.MascotAnimationSpeeds)
		}
	}
}
func TestMascotAnimationSpeedsRepairsOnlyMalformedLocalField(t *testing.T) {
	path := filepath.Join(t.TempDir(), "appearance.json")
	for _, test := range []struct {
		data string
		want sldcfg.MascotAnimationSpeeds
	}{
		{"{\"accent\":\"#123456\",\"homeMascot\":\"creeper\"}", sldcfg.DefaultMascotAnimationSpeeds()},
		{"{\"accent\":\"#123456\",\"homeMascot\":\"creeper\",\"mascotAnimationSpeeds\":\"invalid\"}", sldcfg.DefaultMascotAnimationSpeeds()},
		{"{\"accent\":\"#123456\",\"homeMascot\":\"creeper\",\"mascotAnimationSpeeds\":{\"idle\":150,\"braindance\":80.5,\"spin\":49,\"walk\":60}}", sldcfg.MascotAnimationSpeeds{Idle: 150, Braindance: 100, Spin: 100, Walk: 60, Hop: 100, Float: 100, Look: 100, Stretch: 100}},
	} {
		if err := os.WriteFile(path, []byte(test.data), 0600); err != nil {
			t.Fatal(err)
		}
		got := readAppearanceLibrary(path).Current
		if got.Accent != "#123456" || got.HomeMascot != "creeper" || got.MascotAnimationSpeeds != test.want {
			t.Fatalf("bad recovery: %+v, want %+v", got, test.want)
		}
	}
}
