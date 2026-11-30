package main

import (
	"archive/zip"
	"context"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOverlayModCatalogUsesGameDirectory(t *testing.T) {
	dir := t.TempDir()
	folder := filepath.Join(dir, "mods")
	if err := os.Mkdir(folder, 0700); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{"active.jar", "inactive.jar.disabled"} {
		out, err := os.Create(filepath.Join(folder, file))
		if err != nil {
			t.Fatal(err)
		}
		archive := zip.NewWriter(out)
		entry, err := archive.Create("fabric.mod.json")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := entry.Write([]byte(`{"id":"example","name":"Example Mod","version":"1.2.3","authors":["Author"],"description":"First\nSecond\tline"}`)); err != nil {
			t.Fatal(err)
		}
		if file == "active.jar" {
			icon, err := archive.Create("icon.png")
			if err != nil {
				t.Fatal(err)
			}
			pixels := image.NewNRGBA(image.Rect(0, 0, 8, 8))
			pixels.SetNRGBA(0, 0, color.NRGBA{180, 80, 20, 255})
			if err := png.Encode(icon, pixels); err != nil {
				t.Fatal(err)
			}
		}
		if err := archive.Close(); err != nil {
			t.Fatal(err)
		}
		if err := out.Close(); err != nil {
			t.Fatal(err)
		}
	}
	data, err := overlayModsCatalog(context.Background(), dir)
	icon := "b45014ff" + strings.Repeat("b45014ff", 2) + strings.Repeat("00000000", 21)
	pixels := strings.Repeat(icon, 3) + strings.Repeat("00000000", 21*24)
	expected := "mods-v1\n1\tExample Mod\t1.2.3\tAuthor\tfabric\tactive.jar\tFirst Second line\t" + pixels +
		"\n0\tExample Mod\t1.2.3\tAuthor\tfabric\tinactive.jar.disabled\tFirst Second line\n"
	if err != nil || !strings.EqualFold(string(data), expected) {
		t.Fatalf("unexpected overlay catalog: %q, %v", data, err)
	}
}
