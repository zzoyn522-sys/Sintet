package launcher

import (
	"archive/zip"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestInstanceBackupDirectoryIdentity(t *testing.T) {
	a := filepath.Join(t.TempDir(), "Pack")
	b := filepath.Join(filepath.Dir(a), "pack")
	alias := filepath.Dir(a) + string(os.PathSeparator) + "." + string(os.PathSeparator) + filepath.Base(a)
	if instanceBackupDirectoryName(a) != instanceBackupDirectoryName(alias) {
		t.Fatal("lexical alias should share bucket")
	}
	if runtime.GOOS == "windows" {
		hash := sha256.Sum256([]byte(strings.ToLower(a)))
		if instanceBackupDirectoryName(a) != instanceBackupDirectoryName(b) || instanceBackupDirectoryName(a) != fmt.Sprintf("instance-%x", hash[:12]) {
			t.Fatal("Windows legacy bucket changed")
		}
	} else if instanceBackupDirectoryName(a) == instanceBackupDirectoryName(b) || !strings.HasPrefix(instanceBackupDirectoryName(a), "instance-v2-") {
		t.Fatal("case-sensitive paths collide")
	}
}

func TestLinuxInstanceBackupsCaseAndLegacyPreservation(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("case-sensitive Linux backup fixture")
	}
	root := t.TempDir()
	dest := t.TempDir()
	a, b := filepath.Join(root, "Pack"), filepath.Join(root, "pack")
	for _, p := range []string{a, b} {
		if err := os.MkdirAll(filepath.Join(p, "saves", "world"), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(p, "saves", "world", "level.dat"), []byte(filepath.Base(p)), 0600); err != nil {
			t.Fatal(err)
		}
	}
	resolved, e := filepath.EvalSymlinks(a)
	if e != nil {
		t.Fatal(e)
	}
	alias := filepath.Join(root, "alias")
	if e := os.Symlink(a, alias); e != nil {
		t.Fatal(e)
	}
	oldHash := sha256.Sum256([]byte(strings.ToLower(resolved)))
	historic := filepath.Join(dest, "Instances", fmt.Sprintf("instance-%x", oldHash[:12]))
	if e := os.MkdirAll(historic, 0700); e != nil {
		t.Fatal(e)
	}
	start := time.Date(2026, 12, 31, 10, 0, 0, 0, time.UTC)
	oldTime := start.Add(-time.Hour)
	old := filepath.Join(historic, oldTime.Format(instanceBackupStamp+".zip"))
	legacy := []byte("untouched legacy snapshot")
	if e := os.WriteFile(old, legacy, 0600); e != nil {
		t.Fatal(e)
	}
	if !LastInstanceBackup(dest).Equal(oldTime) {
		t.Fatal("legacy backup not visible")
	}
	prefs := InstanceBackupSettings{Keep: 1, All: true, Items: []string{"worlds"}}
	settings := DefaultSettings(root)
	save := func(p string, at time.Time, interval time.Duration, want bool) {
		t.Helper()
		got, e := SaveInstanceBackup(t.Context(), p, dest, InstalledProfile{}, settings, prefs, interval, at)
		if got != want || e != nil {
			t.Fatalf("backup %s saved=%v err=%v", p, got, e)
		}
	}
	save(a, start, time.Hour, true)
	save(b, start, time.Hour, true)
	save(alias, start.Add(time.Minute), time.Hour, false)
	save(a, start.Add(2*time.Hour), time.Hour, true)
	got, e := os.ReadFile(old)
	if e != nil || string(got) != string(legacy) {
		t.Fatal("legacy archive altered")
	}
	for _, p := range []string{a, b} {
		resolved, e := filepath.EvalSymlinks(p)
		if e != nil {
			t.Fatal(e)
		}
		bucket := filepath.Join(dest, "Instances", instanceBackupDirectoryName(resolved))
		rows, e := os.ReadDir(bucket)
		if e != nil || len(rows) != 1 {
			t.Fatalf("wrong retention for %s: %v %v", p, rows, e)
		}
		z, e := zip.OpenReader(filepath.Join(bucket, rows[0].Name()))
		if e != nil {
			t.Fatal(e)
		}
		f, e := z.Open("saves/world/level.dat")
		if e != nil {
			t.Fatal(e)
		}
		data, e := io.ReadAll(f)
		f.Close()
		z.Close()
		if e != nil || string(data) != filepath.Base(p) {
			t.Fatalf("wrong source archived for %s", p)
		}
	}
	if !LastInstanceBackup(dest).Equal(start.Add(2 * time.Hour)) {
		t.Fatal("new backup not visible")
	}
}
