package main

import (
	"path/filepath"
	"runtime"
	"strings"
)

// Path keys are lexical, not resolved links. Never fold Linux filenames; two
// installations called Pack and pack may coexist on a normal Linux filesystem.
func launcherPathKey(path string) string {
	if path == "" {
		return ""
	}
	path = filepath.Clean(path)
	if runtime.GOOS == "windows" {
		return strings.ToLower(path)
	}
	return path
}

func sameLauncherPath(a, b string) bool {
	if a == "" || b == "" {
		return a == b
	}
	if runtime.GOOS == "windows" {
		return strings.EqualFold(filepath.Clean(a), filepath.Clean(b))
	}
	return filepath.Clean(a) == filepath.Clean(b)
}

type linuxImportRoot struct{ kind, path string }

func linuxImportRoots(home, data string) []linuxImportRoot {
	if !filepath.IsAbs(home) {
		return nil
	}
	if !filepath.IsAbs(data) {
		data = filepath.Join(home, ".local", "share")
	}
	var roots []linuxImportRoot
	add := func(kind string, pieces ...string) {
		roots = append(roots, linuxImportRoot{kind, filepath.Join(pieces...)})
	}
	add("minecraft", home, ".minecraft")
	add("prism", data, "PrismLauncher")
	add("multimc", data, "multimc")
	add("multimc", data, "MultiMC")
	for _, name := range []string{"com.modrinth.theseus", "ModrinthApp"} {
		add("modrinth", data, name)
	}
	fp := filepath.Join(home, ".var", "app")
	add("prism", fp, "org.prismlauncher.PrismLauncher", "data", "PrismLauncher")
	add("minecraft", fp, "com.mojang.Minecraft", ".minecraft")
	for _, name := range []string{"com.modrinth.theseus", "ModrinthApp"} {
		add("modrinth", fp, "com.modrinth.ModrinthApp", "data", name)
	}
	return roots
}
