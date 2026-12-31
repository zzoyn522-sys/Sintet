package sldcfg

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"testing"
)

func TestHomeMascotAppearanceRoundTrip(t *testing.T) {
	public, signer, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	for _, mascot := range homeMascots {
		if mascot == "custom" {
			continue
		} // Covered with an actual image in TestCustomMascot.
		for _, animation := range mascotAnimations {
			t.Run(mascot+"/"+animation, func(t *testing.T) {
				settings := Default()
				settings.HomeMascot, settings.MascotAnimation = mascot, animation
				draft, err := MarshalDraft(Package{Name: "Fixture", Settings: settings, CreatorVersion: "0.1.242"})
				if err != nil {
					t.Fatal(err)
				}
				readDraft, err := OpenDraft(draft)
				if err != nil || readDraft.Settings != settings {
					t.Fatalf("draft round trip got %+v: %v", readDraft.Settings, err)
				}
				file, err := Seal(readDraft, signer)
				if err != nil {
					t.Fatal(err)
				}
				opened, err := Open(file, public)
				if err != nil || opened.Settings != settings {
					t.Fatalf("signed round trip got %+v: %v", opened.Settings, err)
				}
				if mascot == "ascii" && animation == "idle" {
					if opened.FormatVersion >= 19 || bytes.HasPrefix(draft, []byte(draftMagicV19)) {
						t.Fatal("defaults changed the format")
					}
				} else if presetIndex(mascotAnimations[:], animation) >= 4 {
					if opened.FormatVersion != 21 || !bytes.HasPrefix(draft, []byte(draftMagicV21)) {
						t.Fatal("new movement must use v21")
					}
				} else if opened.FormatVersion != 19 || !bytes.HasPrefix(draft, []byte(draftMagicV19)) {
					t.Fatal("mascot presets were not encoded as v19")
				}
			})
		}
	}
}

func TestHomeMascotPresetValidationAndLegacy(t *testing.T) {
	values := Default()
	values.ParticlesSnow = true
	old, err := MarshalDraft(Package{Name: "Legacy", Settings: values})
	if err != nil {
		t.Fatal(err)
	}
	legacy, err := OpenDraft(old)
	if err != nil || legacy.FormatVersion != 18 || !bytes.HasPrefix(old, []byte(draftMagicV18)) || legacy.Settings.HomeMascot != "ascii" || legacy.Settings.MascotAnimation != "idle" || !legacy.Settings.ParticlesSnow {
		t.Fatalf("legacy read: %+v (%v)", legacy, err)
	}
	values.HomeMascot = "https://example.invalid/mob.glb"
	if values.Valid() {
		t.Fatal("accepted a custom asset URL")
	}
	if _, err := MarshalDraft(Package{Name: "Invalid", Settings: values}); err == nil {
		t.Fatal("encoded a custom asset URL")
	}
	values.HomeMascot = "pig"
	values.MascotAnimation = "arbitraryScript()"
	if values.Valid() {
		t.Fatal("accepted an unknown animation")
	}
	values.MascotAnimation = "walk"
	draft, err := MarshalDraft(Package{Name: "Valid", Settings: values})
	if err != nil {
		t.Fatal(err)
	}
	for _, index := range []int{len(draft) - 2, len(draft) - 1} {
		damaged := bytes.Clone(draft)
		damaged[index] = 255
		if _, err := OpenDraft(damaged); err == nil {
			t.Fatalf("accepted preset enum 255 at %d", index)
		}
	}
	if _, err := OpenDraft(draft[:len(draft)-1]); err == nil {
		t.Fatal("accepted truncated presets")
	}
}
