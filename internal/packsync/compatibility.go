package packsync

import "strings"

func samePlatform(a, b Manifest) bool {
	if a.Game != b.Game || a.Loader != b.Loader {
		return false
	}
	left, right := a.LoaderVersion, b.LoaderVersion
	if a.Loader == "forge" {
		left = strings.TrimPrefix(left, a.Game+"-")
		right = strings.TrimPrefix(right, b.Game+"-")
	}
	return left == right
}

func contentFiles(m Manifest, modsOnly bool) map[string]File {
	files := make(map[string]File)
	for _, file := range m.Files {
		if !modsOnly || strings.HasPrefix(file.Path, "mods/") {
			files[file.Path] = file
		}
	}
	return files
}

func sameFiles(a, b Manifest, modsOnly, allowExtraConfigs bool) bool {
	if !samePlatform(a, b) {
		return false
	}
	local, expected := contentFiles(a, modsOnly), contentFiles(b, modsOnly)
	for name, want := range expected {
		got, exists := local[name]
		if !exists || got.SHA256 != want.SHA256 || got.Size != want.Size {
			return false
		}
	}
	for name := range local {
		if _, exists := expected[name]; !exists && (!allowExtraConfigs || strings.HasPrefix(name, "mods/")) {
			return false
		}
	}
	return true
}

func SameContent(a, b Manifest) bool { return sameFiles(a, b, false, false) }

func Compatible(local, expected Manifest) bool { return sameFiles(local, expected, true, false) }
