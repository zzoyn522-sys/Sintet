//go:build linux && cgo

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestLinuxModrinthDBReadOnly(t *testing.T) {
	for _, schema := range []string{"legacy", "current"} {
		t.Run(schema, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "Тест ? # диска")
			src, err := os.ReadFile(filepath.Join("testdata", "import-"+schema+".sqlite3"))
			if err != nil {
				t.Fatal(err)
			}
			importFixtureFile(t, dir, "profiles/Fabric Pack/mods/test.jar", "fixture")
			importFixtureFile(t, dir, "outside/options.txt", "must not import this")
			p := filepath.Join(dir, "app.db")
			if err = os.WriteFile(p, src, 0400); err != nil {
				t.Fatal(err)
			}
			found := readModrinthImports(dir)
			if len(found) != 1 || found[0].Name != "Fabric test" || found[0].Loader != "fabric" || found[0].LoaderVersion != "0.16.14" || found[0].Folder != filepath.Join(dir, "profiles", "Fabric Pack") {
				t.Fatalf("unexpected %s database entries: %#v", schema, found)
			}
			after, err := os.ReadFile(p)
			if err != nil || !bytes.Equal(src, after) {
				t.Fatal("source DB changed", err)
			}
			for _, suf := range []string{"-wal", "-shm", "-journal"} {
				if _, err := os.Stat(p + suf); !os.IsNotExist(err) {
					t.Errorf("sidecar %s created", suf)
				}
			}
		})
	}
}
