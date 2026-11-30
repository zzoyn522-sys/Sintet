package worldsync

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFixture(t *testing.T, root, name string, content []byte) {
	t.Helper()
	file := filepath.Join(root, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, content, 0600); err != nil {
		t.Fatal(err)
	}
}

func TestTransferReusesBlocksAndPublishesOnlyVerifiedWorld(t *testing.T) {
	ctx := context.Background()
	source, cache, saves := t.TempDir(), t.TempDir(), t.TempDir()
	pack := strings.Repeat("a", 64)
	region := append(bytes.Repeat([]byte{1}, ChunkSize), 2)
	writeFixture(t, source, "level.dat", []byte("world metadata"))
	writeFixture(t, source, "region/r.0.0.mca", region)
	writeFixture(t, source, "playerdata/player.dat", []byte("inventory"))
	writeFixture(t, source, "DIM-1/empty", nil)
	writeFixture(t, source, "session.lock", []byte("lock"))
	first, err := Scan(ctx, source, cache, pack)
	if err != nil {
		t.Fatal(err)
	}
	guestCache := t.TempDir()
	requested := 0
	fetch := func(_ context.Context, hash string) (io.ReadCloser, error) {
		requested++
		return os.Open(filepath.Join(cache, hash))
	}
	if err := Receive(ctx, first, guestCache, fetch); err != nil || requested != 4 {
		t.Fatalf("receive requested %d blocks: %v", requested, err)
	}

	region[len(region)-1] = 3
	writeFixture(t, source, "region/r.0.0.mca", region)
	next, err := Scan(ctx, source, cache, pack)
	if err != nil || first.Digest == next.Digest {
		t.Fatalf("next revision: %v", err)
	}
	requested = 0
	if err := Receive(ctx, next, guestCache, fetch); err != nil || requested != 1 {
		t.Fatalf("incremental receive requested %d blocks: %v", requested, err)
	}

	writeFixture(t, saves, "existing/level.dat", []byte("existing world"))
	if _, err := Install(ctx, next, strings.Repeat("b", 64), guestCache, saves); err == nil {
		t.Fatal("installed a world into an incompatible pack")
	}
	corrupt := digest([]byte("inventory"))
	writeFixture(t, guestCache, corrupt, []byte("corrupted"))
	if _, err := Install(ctx, next, pack, guestCache, saves); err == nil {
		t.Fatal("accepted a corrupt block")
	}
	if files, err := os.ReadDir(saves); err != nil || len(files) != 1 || files[0].Name() != "existing" {
		t.Fatalf("partially published world: %v, %v", files, err)
	}
	if err := Receive(ctx, next, guestCache, fetch); err != nil {
		t.Fatal(err)
	}
	world, err := Install(ctx, next, pack, guestCache, saves)
	if err != nil {
		t.Fatal(err)
	}
	paths := map[string][]byte{
		"level.dat":             []byte("world metadata"),
		"region/r.0.0.mca":      region,
		"playerdata/player.dat": []byte("inventory"),
		"DIM-1/empty":           {},
	}
	for name, want := range paths {
		data, err := os.ReadFile(filepath.Join(world, filepath.FromSlash(name)))
		if err != nil || !bytes.Equal(data, want) {
			t.Fatalf("bad %s: %v", name, err)
		}
	}
	if _, err := os.Stat(filepath.Join(world, "session.lock")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("session lock copied: %v", err)
	}
	retry, err := Install(ctx, next, pack, guestCache, saves)
	if err != nil || retry == world {
		t.Fatalf("retry replaced a world: %v", err)
	}
}

func TestManifestRejectsUnportableAndCollidingPaths(t *testing.T) {
	for _, paths := range [][]string{
		{"../escaped"}, {"D:escape"}, {"AUX.dat"}, {"session.lock/hidden"},
		{"region/r.0.0.mca", "REGION/R.0.0.MCA"},
		{"Dir", "dir/file"}, {"Dir/file", "dir"}, {"Dir/left", "dir/right"},
	} {
		t.Run(strings.Join(paths, "|"), func(t *testing.T) {
			m := Manifest{Format: 1, PackDigest: strings.Repeat("a", 64), Files: []File{
				{Path: "level.dat", Size: 1, Chunks: []string{digest([]byte{1})}},
			}}
			for _, name := range paths {
				m.Files = append(m.Files, File{Path: name, Chunks: []string{}})
			}
			sortFiles(m.Files)
			raw, err := m.unsigned()
			if err != nil {
				t.Fatal(err)
			}
			m.Digest = digest(raw)
			if _, err := m.Blocks(); err == nil {
				t.Fatal("accepted invalid world paths")
			}
		})
	}
}
