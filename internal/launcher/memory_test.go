package launcher

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAutomaticMemoryThresholds(t *testing.T) {
	for _, tc := range []struct {
		total, mods, want int
		modded            bool
	}{
		{16384, 0, 3072, false},
		{16384, 50, 4096, true},
		{16384, 51, 6144, true},
		{16384, 199, 6144, true},
		{16384, 200, 8192, true},
		{8192, 200, 5376, true},
		{4096, 200, 1536, true},
	} {
		if got := recommendMemory(tc.total, tc.mods, tc.modded); got.MemoryMB != tc.want {
			t.Errorf("total=%d mods=%d: got %d MB, want %d MB", tc.total, tc.mods, got.MemoryMB, tc.want)
		}
	}
}

func TestAutomaticMemoryCountsEnabledModsInBuildDirectory(t *testing.T) {
	s := &Service{Root: t.TempDir()}
	profile := Receipt{ID: "build-pack", Loader: "fabric"}
	folder := filepath.Join(s.gameDirectory(profile, "shared"), "mods")
	if err := os.MkdirAll(filepath.Join(folder, "directory.jar"), 0755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"mod.JAR", "disabled.jar.disabled", "readme.txt"} {
		if err := os.WriteFile(filepath.Join(folder, name), nil, 0644); err != nil {
			t.Fatal(err)
		}
	}
	if got := s.memoryForReceipt(profile, "shared", 16384); got.Mods != 1 || got.MemoryMB != 4096 {
		t.Fatalf("build memory plan = %+v", got)
	}
	profile.Loader = "vanilla"
	if got := s.memoryForReceipt(profile, "shared", 16384); got.Mods != 0 || got.MemoryMB != 3072 {
		t.Fatalf("vanilla memory plan = %+v", got)
	}
}
