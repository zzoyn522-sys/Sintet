//go:build linux

package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func autostartReleaseFixture(t *testing.T, root, label string) string {
	t.Helper()
	names := []string{"PACKAGE_VERSION", "Sintet.png", "libsintet-glfw.so", "linux.md", "manage.py", "sintet", "sintet-overlay-preview"}
	var sums strings.Builder
	files := map[string][]byte{}
	for _, n := range names {
		b := []byte("fixture " + n + " " + label)
		if n == "PACKAGE_VERSION" {
			b = []byte(label + "\n")
		}
		files[n] = b
		fmt.Fprintf(&sums, "%x  %s\n", sha256.Sum256(b), n)
	}
	sha := sha256.Sum256([]byte(sums.String()))
	files["SHA256SUMS"] = []byte(sums.String())
	rel := "releases/" + label + "-" + fmt.Sprintf("%x", sha[:6])
	dir := filepath.Join(root, rel)
	if e := os.MkdirAll(dir, 0700); e != nil {
		t.Fatal(e)
	}
	for n, b := range files {
		if e := os.WriteFile(filepath.Join(dir, n), b, 0600); e != nil {
			t.Fatal(e)
		}
	}
	return rel
}

func TestLinuxManagedAutostartStablePointer(t *testing.T) {
	root, config := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "owner"), []byte("Sintet user release store v1\n"), 0600); err != nil {
		t.Fatal(err)
	}
	old := autostartReleaseFixture(t, root, "1.1.28-alpha9")
	next := autostartReleaseFixture(t, root, "1.1.28-alpha10")
	cur := filepath.Join(root, "current")
	if e := os.Symlink(old, cur); e != nil {
		t.Fatal(e)
	}
	oldExe := filepath.Join(root, old, "sintet")
	newExe := filepath.Join(root, next, "sintet")
	target := filepath.Join(cur, "sintet")
	if got, ok := linuxAutostartTarget(root, oldExe); !ok || got != target {
		t.Fatalf("managed target %s %v", got, ok)
	}
	if e := repairLinuxAutostart(config, root, oldExe); e != nil {
		t.Fatal(e)
	}
	entry := filepath.Join(config, "autostart", "sintet-launcher.desktop")
	if _, e := os.Lstat(entry); !os.IsNotExist(e) {
		t.Fatal("created absent user entry")
	}
	if e := writeLinuxAutostart(config, oldExe, true); e != nil {
		t.Fatal(e)
	}
	if e := os.Remove(cur); e != nil {
		t.Fatal(e)
	}
	if e := os.Symlink(next, cur); e != nil {
		t.Fatal(e)
	}
	if got, ok := linuxAutostartTarget(root, oldExe); ok || got != oldExe {
		t.Fatal("stale executable accepted as current")
	}
	if e := repairLinuxAutostart(config, root, newExe); e != nil {
		t.Fatal(e)
	}
	want, _ := linuxAutostartEntry(target)
	b, e := os.ReadFile(entry)
	if e != nil || string(b) != want {
		t.Fatal("stale entry not repaired")
	}
	before, _ := filepath.EvalSymlinks(target)
	if before != newExe {
		t.Fatal(before)
	}
	if e := os.Remove(cur); e != nil {
		t.Fatal(e)
	}
	if e := os.Symlink(old, cur); e != nil {
		t.Fatal(e)
	}
	after, _ := filepath.EvalSymlinks(target)
	if after != oldExe {
		t.Fatal(after)
	}
	b, e = os.ReadFile(entry)
	if e != nil || string(b) != want {
		t.Fatal("pointer switch broke desktop entry")
	}
	portable := filepath.Join(t.TempDir(), "sintet")
	if got, ok := linuxAutostartTarget(root, portable); ok || got != portable {
		t.Fatal("portable rewritten")
	}
	for _, custom := range []string{"user-owned\n", want + "# user edit\n", strings.Replace(want, target, portable, 1)} {
		if e := os.WriteFile(entry, []byte(custom), 0600); e != nil {
			t.Fatal(e)
		}
		if e := repairLinuxAutostart(config, root, oldExe); e != nil {
			t.Fatal(e)
		}
		b, e := os.ReadFile(entry)
		if e != nil || string(b) != custom {
			t.Fatal("user entry changed")
		}
	}
	if e := os.Remove(entry); e != nil {
		t.Fatal(e)
	}
	outside := filepath.Join(t.TempDir(), "entry")
	historic, _ := linuxAutostartEntry(oldExe)
	if e := os.WriteFile(outside, []byte(historic), 0600); e != nil {
		t.Fatal(e)
	}
	if e := os.Symlink(outside, entry); e != nil {
		t.Fatal(e)
	}
	if e := repairLinuxAutostart(config, root, oldExe); e != nil {
		t.Fatal(e)
	}
	b, e = os.ReadFile(outside)
	if e != nil || string(b) != historic {
		t.Fatal("symlink target changed")
	}
}
