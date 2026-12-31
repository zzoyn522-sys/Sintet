//go:build linux

package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"os"
	"path/filepath"
	"testing"
)

func TestLinuxAgentCacheAndContents(t *testing.T) {
	dir := t.TempDir()
	first, err := installGameBridge(dir)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if i == 1 {
			if err = os.WriteFile(first, []byte("incomplete old copy"), 0600); err != nil {
				t.Fatal(err)
			}
		}
		path, err := installGameBridge(dir)
		if err != nil || path != first || filepath.Base(path) != "sintet-bridge.jar" {
			t.Fatalf("install %d: %q (%v)", i, path, err)
		}
		data, err := os.ReadFile(path)
		if err != nil || sha256.Sum256(data) != sha256.Sum256(gameBridgeBinary) {
			t.Fatal("wrong cached agent")
		}
	}
	r, err := zip.NewReader(bytes.NewReader(gameBridgeBinary), int64(len(gameBridgeBinary)))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"META-INF/MANIFEST.MF": false, "sintet/bridge/SintetBridge.class": false,
		"sintet/bridge/SintetBridge$Activity.class": false, "sintet/bridge/SintetBridge$LegacyCapacity.class": false,
		"sintet/bridge/VoicePose.class": false, "sintet/bridge/ServerLatency.class": false,
		"sintet/bridge/MixedLobbyLogin.class": false, "sintet/bridge/GameLobbyLimit.class": false}
	for _, f := range r.File {
		if _, ok := want[f.Name]; ok {
			want[f.Name] = true
		}
	}
	for name, found := range want {
		if !found {
			t.Errorf("missing %s", name)
		}
	}
}
