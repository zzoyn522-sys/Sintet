package worldsync

import (
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows"
)

func TestActiveWorldIsSelectedBySessionLock(t *testing.T) {
	instance := t.TempDir()
	for _, folder := range []string{"First", "Actually open"} {
		world := filepath.Join(instance, "saves", folder)
		writeFixture(t, world, "session.lock", []byte{1})
		writeFixture(t, world, "level.dat", []byte{2, 3})
	}
	target := filepath.Join(instance, "saves", "Actually open")
	file, err := os.OpenFile(filepath.Join(target, "session.lock"), os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var offset windows.Overlapped
	handle := windows.Handle(file.Fd())
	if err := windows.LockFileEx(handle, windows.LOCKFILE_EXCLUSIVE_LOCK, 0, 1, 0, &offset); err != nil {
		t.Fatal(err)
	}
	name, size, err := Active(instance)
	if err != nil || name != target || size != 2 {
		t.Fatalf("got %q, %d, %v", name, size, err)
	}
	if err := windows.UnlockFileEx(handle, 0, 1, 0, &offset); err != nil {
		t.Fatal(err)
	}
	if _, err := ActiveDirectory(instance); err == nil {
		t.Fatal("selected an unlocked save")
	}
}
