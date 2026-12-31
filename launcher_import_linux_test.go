package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLinuxImportDiscoveryAndPathIdentity(t *testing.T) {
	home := t.TempDir()
	data := filepath.Join(home, "custom-data")
	cfg := filepath.Join(home, "custom-config")
	t.Setenv("HOME", home)
	t.Setenv("XDG_DATA_HOME", data)
	t.Setenv("THESEUS_CONFIG_DIR", "")
	makePrism := func(parent, name string) {
		dir := filepath.Join(parent, "instances", name)
		importFixtureFile(t, dir, "instance.cfg", "[General]\nname="+name+"\n")
		importFixtureFile(t, dir, "mmc-pack.json", `{"components":[{"uid":"net.minecraft","version":"1.21.1"}]}`)
		importFixtureFile(t, dir, ".minecraft/options.txt", "fov:80")
	}
	makePrism(filepath.Join(data, "PrismLauncher"), "A")
	makePrism(filepath.Join(data, "PrismLauncher"), "a")
	makePrism(filepath.Join(home, ".var", "app", "org.prismlauncher.PrismLauncher", "data", "PrismLauncher"), "Flatpak pack")
	importFixtureFile(t, filepath.Join(home, ".minecraft"), "versions/1.20.4/1.20.4.json", `{}`)
	found := detectLauncherImports(cfg, home, documentsFolder(), "", filepath.Join(home, "target"))
	got := map[string]string{}
	for _, item := range found {
		got[item.Folder] = item.ID
	}
	a := got[filepath.Join(data, "PrismLauncher", "instances", "A", ".minecraft")]
	b := got[filepath.Join(data, "PrismLauncher", "instances", "a", ".minecraft")]
	if len(got) != 4 || a == "" || b == "" || a == b {
		t.Fatalf("incorrect XDG, Flatpak, vanilla or case-sensitive IDs: %#v", got)
	}
	if sameLauncherPath(filepath.Join(home, "Games"), filepath.Join(home, "games")) {
		t.Fatal("distinct Linux directories compare equal")
	}
	if !sameLauncherPath(home+"/./Games", home+"/Games") {
		t.Fatal("lexically identical paths differ")
	}
}

func TestLinuxImportNoTraversal(t *testing.T) {
	root := t.TempDir()
	if err := os.Symlink(t.TempDir(), filepath.Join(root, "link")); err != nil {
		t.Fatal(err)
	}
	if safeImportDir(filepath.Join(root, "link")) || pathWithin(root, filepath.Join(root, "..", "external")) {
		t.Fatal("source is outside allowed tree")
	}
}
