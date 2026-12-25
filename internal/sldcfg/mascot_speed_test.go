package sldcfg

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"testing"
)

func TestMascotAnimationSpeedsFormatAndValidation(t *testing.T) {
	settings := Default()
	settings.HomeMascot, settings.MascotAnimation = "steve", "spin"
	base := Package{Name: "Mascot", Settings: settings, CreatorVersion: "0.1.243"}
	old, err := MarshalDraft(base)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(old, []byte(draftMagicV19)) {
		t.Fatal("default speeds must preserve v19")
	}
	read, err := OpenDraft(old)
	if err != nil || read.Settings.MascotAnimationSpeeds != DefaultMascotAnimationSpeeds() {
		t.Fatalf("v19 migration: %+v, %v", read.Settings.MascotAnimationSpeeds, err)
	}

	speeds := MascotAnimationSpeeds{Idle: 50, Braindance: 170, Spin: 200, Walk: 90, Hop: 100, Float: 100, Look: 100, Stretch: 100}
	base.Settings.MascotAnimationSpeeds = speeds
	draft, err := MarshalDraft(base)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(draft, []byte(draftMagicV20)) || !bytes.Equal(draft[4:len(draft)-4], old[4:]) {
		t.Fatal("v20 must only append its fixed speed payload to v19")
	}
	pack, err := OpenDraft(draft)
	if err != nil || pack.Settings != base.Settings {
		t.Fatalf("v20 draft round trip: %v", err)
	}
	public, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signed, err := Seal(base, key)
	if err != nil {
		t.Fatal(err)
	}
	opened, err := Open(signed, public)
	if err != nil || opened.FormatVersion != 20 || opened.Settings != base.Settings {
		t.Fatalf("v20 signed round trip got format %d: %v", opened.FormatVersion, err)
	}
	for _, bad := range []byte{0, 49, 55, 201, 255} {
		damaged := bytes.Clone(draft)
		damaged[len(damaged)-2] = bad
		if _, err := OpenDraft(damaged); err == nil {
			t.Fatalf("accepted invalid preset speed %d", bad)
		}
	}
	if _, err := OpenDraft(draft[:len(draft)-1]); err == nil {
		t.Fatal("accepted truncated v20")
	}
	base.Settings.MascotAnimationSpeeds.Walk = 115
	if _, err := MarshalDraft(base); err == nil {
		t.Fatal("encoded off-step speed")
	}
}
