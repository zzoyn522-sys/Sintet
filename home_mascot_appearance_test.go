package main

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"sintet/internal/sldcfg"
)

func TestCustomMascot(t *testing.T) {
	for _, ext := range []string{".png", ".gif"} {
		t.Run(ext, func(t *testing.T) {
			dir := t.TempDir()
			app := &App{appearance: defaultAppearance(), appearancePath: filepath.Join(dir, "appearance.json"), backgroundDir: filepath.Join(dir, "Backgrounds"), appearanceSlots: make([]AppearanceSlot, initialAppearanceSlots)}
			var data bytes.Buffer
			frame := image.NewPaletted(image.Rect(0, 0, 8, 6), color.Palette{color.Transparent, color.White})
			frame.SetColorIndex(1, 1, 1)
			var err error
			if ext == ".gif" {
				next := image.NewPaletted(frame.Rect, frame.Palette)
				next.SetColorIndex(4, 4, 1)
				err = gif.EncodeAll(&data, &gif.GIF{Image: []*image.Paletted{frame, next}, Delay: []int{10, 25}})
			} else {
				err = png.Encode(&data, frame)
			}
			if err != nil {
				t.Fatal(err)
			}
			source := filepath.Join(dir, "mascot"+ext)
			if err := os.WriteFile(source, data.Bytes(), 0600); err != nil {
				t.Fatal(err)
			}
			name, err := app.importAppearanceMascot(source)
			if err != nil || !strings.HasSuffix(name, ext) {
				t.Fatalf("import %s: %v", name, err)
			}
			if err := os.Remove(source); err != nil {
				t.Fatal(err)
			}
			settings := defaultAppearance()
			settings.HomeMascot = "custom"
			settings.MascotFile = name
			settings.MascotAnimation = "float"
			settings.MascotAnimationSpeeds.Float = 160
			if err := app.SaveAppearance(settings); err != nil {
				t.Fatal(err)
			}
			if err := app.SaveAppearanceSlot(0, "Custom", settings); err != nil {
				t.Fatal(err)
			}
			if got := readAppearanceLibrary(app.appearancePath).Current; got != settings {
				t.Fatal("lost custom image or speed after restart")
			}
			_, _, draft, err := app.appearanceDraft(0, nil)
			if err != nil {
				t.Fatal(err)
			}
			pack, err := sldcfg.OpenDraft(draft)
			if err != nil || pack.Settings.MascotFile != "" || pack.FormatVersion != 21 || !bytes.Equal(pack.Mascot, data.Bytes()) || pack.Settings.MascotAnimationSpeeds.Float != 160 {
				t.Fatalf("bad image draft: %v", err)
			}
			if _, err := sldcfg.OpenDraft(draft[:len(draft)-1]); err == nil {
				t.Fatal("accepted truncated image")
			}
			if err := app.SaveAppearance(defaultAppearance()); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(filepath.Join(app.backgroundDir, name)); err != nil {
				t.Fatal("removed another slot's image", err)
			}
		})
	}
}

func TestCustomMascotValidation(t *testing.T) {
	settings := defaultAppearance()
	settings.HomeMascot = "custom"
	for _, name := range []string{"", "../file.png", "https://example.invalid/a.gif", strings.Repeat("a", 32) + ".mp4"} {
		settings.MascotFile = name
		if settings.Valid() {
			t.Fatalf("bad asset %s", name)
		}
	}
	for _, data := range [][]byte{[]byte("GIF89a"), []byte("<svg/>"), make([]byte, sldcfg.MaxMascot+1)} {
		if _, err := sldcfg.MascotExtension(data); err == nil {
			t.Fatal("accepted malformed image")
		}
	}
}

func TestHomeMascotSavedAppearanceLibrary(t *testing.T) {
	dir := t.TempDir()
	app := &App{appearance: defaultAppearance(), appearancePath: filepath.Join(dir, "appearance.json"), backgroundDir: filepath.Join(dir, "Backgrounds"), appearanceSlots: make([]AppearanceSlot, initialAppearanceSlots)}
	settings := defaultAppearance()
	settings.HomeMascot = "alex"
	settings.MascotAnimation = "braindance"
	if err := app.SaveAppearance(settings); err != nil {
		t.Fatal(err)
	}
	if err := app.SaveAppearanceSlot(0, "Mascot", settings); err != nil {
		t.Fatal(err)
	}
	if err := app.SetActiveAppearanceSlot(0); err != nil {
		t.Fatal(err)
	}
	lib := readAppearanceLibrary(app.appearancePath)
	if lib.ActiveSlot != 1 || lib.Current != settings || lib.Slots[0].Settings != settings {
		t.Fatalf("restart lost current/theme preferences: %+v", lib)
	}
	_, _, draft, err := app.appearanceDraft(0, nil)
	if err != nil {
		t.Fatal(err)
	}
	p, err := sldcfg.OpenDraft(draft)
	if err != nil || p.Settings.HomeMascot != "alex" || p.Settings.MascotAnimation != "braindance" {
		t.Fatalf("export draft lost mascot: %+v (%v)", p.Settings, err)
	}
}

func TestHomeMascotOldAndMalformedLocalFilePreservesTheme(t *testing.T) {
	path := filepath.Join(t.TempDir(), "appearance.json")
	for _, test := range []struct{ document, mascot, animation string }{
		{"{\"accent\":\"#145566\"}", "ascii", "idle"},
		{"{\"accent\":\"#145566\",\"homeMascot\":\"../../Downloads/mod\",\"mascotAnimation\":\"spin\"}", "ascii", "spin"},
		{"{\"accent\":\"#145566\",\"homeMascot\":\"hidden\",\"mascotAnimation\":\"unknown()\"}", "hidden", "idle"},
		{"{\"accent\":\"#145566\",\"homeMascot\":{\"url\":\"https://example.invalid/mob.glb\"},\"mascotAnimation\":[\"spin\"]}", "ascii", "idle"},
	} {
		if err := os.WriteFile(path, []byte(test.document), 0600); err != nil {
			t.Fatal(err)
		}
		lib := readAppearanceLibrary(path)
		if lib.Current.Accent != "#145566" || lib.Current.HomeMascot != test.mascot || lib.Current.MascotAnimation != test.animation {
			t.Fatalf("appearance migration was not field-local: %+v", lib.Current)
		}
	}
}

func TestHomeMascotHostedLegacyRejectionIsExplicit(t *testing.T) {
	rejection := errors.New("Оформление не прошло проверку формата или ресурсов.")
	unconnected := errors.New("network down")
	settings := sldcfg.Default()
	legacy, err := sldcfg.MarshalDraft(sldcfg.Package{Name: "Legacy", Settings: settings})
	if err != nil {
		t.Fatal(err)
	}
	settings.HomeMascot = "steve"
	mascot, err := sldcfg.MarshalDraft(sldcfg.Package{Name: "Mascot", Settings: settings})
	if err != nil {
		t.Fatal(err)
	}
	if themeDraftSharingError(mascot, rejection) != errMascotThemeSharing {
		t.Fatal("v19 format rejection was not explained")
	}
	if themeDraftSharingError(legacy, rejection) != rejection || themeDraftSharingError(mascot, unconnected) != unconnected {
		t.Fatal("unrelated sharing errors were changed")
	}
}
