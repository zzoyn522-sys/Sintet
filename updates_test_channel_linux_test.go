//go:build linux

package main

import (
	"os"
	"path/filepath"
	"sintet/internal/linuxupdate"
	"strings"
	"testing"
)

func TestLinuxUpdateAccountScopedSelection(t *testing.T) {
	root := t.TempDir()
	key := strings.Repeat("a", 32)
	other := strings.Repeat("b", 32)
	if e := os.MkdirAll(filepath.Join(root, "accounts"), 0700); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(accountUpdateChannelPath(root, key), []byte("test"), 0600); e != nil {
		t.Fatal(e)
	}
	if selectedLinuxUpdateChannel(root, key) != "stable" {
		t.Fatal("copied Windows selection")
	}
	p := linuxSelectedChannelPath(root, key)
	if e := os.WriteFile(p, []byte("test"), 0600); e != nil {
		t.Fatal(e)
	}
	if selectedLinuxUpdateChannel(root, key) != "test" || selectedLinuxUpdateChannel(root, other) != "stable" || linuxSelectedChannelPath(root, "../escape") != "" {
		t.Fatal("selection leaked")
	}
	a := &App{profiles: &profileRoster{root: root, active: key, slots: []*profileSlot{{profileRecord: profileRecord{Key: key, Provider: "local"}}}}, updates: newUpdateManager(root)}
	sel := a.linuxSelection()
	if sel.channel != "test" {
		t.Fatal(sel)
	}
	if e := a.setLinuxUpdateChannel("test"); e == nil {
		t.Fatal("anonymous TEST selection allowed")
	}
	if e := a.setLinuxUpdateChannel("beta"); e == nil {
		t.Fatal("Windows Beta allowed on Linux")
	}
	if e := a.setLinuxUpdateChannel("stable"); e != nil {
		t.Fatal(e)
	}
	if a.checkLinuxSelection(sel) == nil {
		t.Fatal("old offer still current")
	}
	if selectedUpdateChannel(root, key) != "test" {
		t.Fatal("Windows preference modified")
	}
}
func TestLinuxTestReleaseBuildIdentity(t *testing.T) {
	old := linuxReleaseSuffix
	t.Cleanup(func() { linuxReleaseSuffix = old })
	linuxReleaseSuffix = "-test17"
	a := &App{}
	info := a.LauncherBuildInfo()
	if linuxupdate.VersionChannel(linuxPackageVersion()) != "test" || info.Channel != "test" || info.Build != linuxPackageVersion() || !strings.HasSuffix(info.Label, "Linux TEST 17") {
		t.Fatal(info)
	}
}
