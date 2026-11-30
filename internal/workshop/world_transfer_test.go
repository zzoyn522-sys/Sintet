package workshop

import (
	"bytes"
	"compress/gzip"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
)

func TestPrepareWorldForHostKeepsBothPlayers(t *testing.T) {
	host := uuid.MustParse("00000000-0000-4000-8000-000000000001")
	guest := uuid.MustParse("00000000-0000-4000-8000-000000000002")
	world := t.TempDir()
	level := filepath.Join(world, "level.dat")
	player := append([]byte{11, 0, 4, 'U', 'U', 'I', 'D', 0, 0, 0, 4}, host[:]...)
	player = append(player, 3, 0, 2, 'X', 'p', 0, 0, 0, 42, 0)
	worldPrefix := []byte{10, 0, 0, 10, 0, 4, 'D', 'a', 't', 'a'}
	tag := []byte{10, 0, 6, 'P', 'l', 'a', 'y', 'e', 'r'}
	if err := writeWorldMetadata(level, worldPrefix, tag, player, []byte{0, 0}); err != nil {
		t.Fatal(err)
	}
	if err := writeWorldMetadata(level+"_old", worldPrefix, tag, player, []byte{0, 0}); err != nil {
		t.Fatal(err)
	}
	players := filepath.Join(world, "playerdata")
	if err := os.Mkdir(players, 0700); err != nil {
		t.Fatal(err)
	}
	guestFile := filepath.Join(players, guest.String()+".dat")
	guestData := []byte("guest keeps their own inventory")
	if err := os.WriteFile(guestFile, guestData, 0600); err != nil {
		t.Fatal(err)
	}
	if err := PrepareWorldForHost(world, guest.String()); err == nil {
		t.Fatal("accepted an embedded inventory under the wrong UUID")
	}
	if err := PrepareWorldForHost(world, host.String()); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{level, level + "_old"} {
		_, fields, err := readWorldMetadata(file)
		if err != nil || fields["Player"].kind != 0 {
			t.Fatalf("embedded inventory was not cleared in %s: %v", file, err)
		}
	}
	onDisk, err := os.ReadFile(guestFile)
	if err != nil || !bytes.Equal(onDisk, guestData) {
		t.Fatalf("recipient inventory changed: %v", err)
	}
	h, err := os.Open(filepath.Join(players, host.String()+".dat"))
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()
	r, err := gzip.NewReader(h)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	decoded, err := io.ReadAll(r)
	if err != nil || !bytes.Equal(decoded, append([]byte{10, 0, 0}, player...)) {
		t.Fatalf("former host inventory not copied: %v", err)
	}
}
