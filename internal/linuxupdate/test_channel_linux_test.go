//go:build linux

package linuxupdate

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLinuxTestChannelVersionPolicy(t *testing.T) {
	for _, p := range [][2]string{{"1.1.28-test2", "1.1.28-test1"}, {"1.1.28-alpha11", "1.1.28-alpha10"}} {
		if !Newer(p[0], p[1]) {
			t.Fatal(p)
		}
	}
	for _, p := range [][2]string{{"1.1.28-test99", "1.1.28-alpha11"}, {"1.1.28-alpha99", "1.1.28-test1"}, {"1.1.28-test01", "1.1.28-test1"}, {"1.1.28-test1", "1.1.28-test1"}} {
		if Newer(p[0], p[1]) {
			t.Fatal(p)
		}
	}
	if CanSwitch("1.1.28-test1", "1.1.28-alpha10") || CanSwitch("1.1.28-alpha10", "1.1.28-test1") || CanSwitch("1.1.28-test2", "1.1.28-test1") || !CanSwitch("1.1.28-test1", "1.1.28-alpha11") || !CanSwitch("1.1.28-alpha11", "1.1.28-test99") {
		t.Fatal("wrong transition policy")
	}
}
func TestLinuxTestChannelSignedOfferAndRevocation(t *testing.T) {
	root, store, old := initStore(t)
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	var alphaManifest, alphaArchive []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			t.Error("public alpha leaked bearer")
		}
		if r.URL.Path == "/linux/alpha/latest.json" {
			_, _ = w.Write(alphaManifest)
		} else {
			_, _ = w.Write(alphaArchive)
		}
	}))
	defer srv.Close()
	alpha := newClient(pub, srv.URL+"/linux/alpha")
	release := func(version, base string, archive []byte) Release {
		return Release{Schema: 1, Platform: "linux", Arch: "amd64", Channel: VersionChannel(version), Version: version, URL: base + "/Sintet-" + version + "-linux-x86_64.tar.gz", SHA256: fmt.Sprintf("%x", sha256.Sum256(archive)), Size: int64(len(archive))}
	}
	alphaVersion := FirstChannelAwareAlpha
	alphaArchive = packageBytes(t, makeFiles(alphaVersion), "")
	ap := release(alphaVersion, alpha.base, alphaArchive)
	alphaManifest = signed(priv, ap)
	authorized := true
	var testArchive, testManifest []byte
	var tp Release
	downloads := 0
	testClient, e := NewTest(hex.EncodeToString(pub), func(context.Context) ([]byte, error) {
		if !authorized {
			return nil, errors.New("badge revoked")
		}
		return testManifest, nil
	}, func(_ context.Context, version string) (*http.Response, error) {
		if !authorized || version != tp.Version {
			return nil, errors.New("access denied")
		}
		downloads++
		return &http.Response{StatusCode: 200, ContentLength: int64(len(testArchive)), Body: io.NopCloser(bytes.NewReader(testArchive))}, nil
	})
	if e != nil {
		t.Fatal(e)
	}
	setTest := func(v string) {
		testArchive = packageBytes(t, makeFiles(v), "")
		tp = release(v, TestBase, testArchive)
		testManifest = signed(priv, tp)
	}
	setTest("1.1.28-test1")
	if e = testClient.StageSwitch(t.Context(), tp, store, nil); e == nil || downloads != 0 {
		t.Fatal("legacy alpha accepted TEST")
	}
	if ptr, _ := os.Readlink(filepath.Join(root, "current")); ptr != old {
		t.Fatal("legacy pointer changed")
	}
	if e = alpha.Stage(t.Context(), ap, store, nil); e != nil {
		t.Fatal(e)
	}
	open := func() *Store {
		t.Helper()
		ptr, e := os.Readlink(filepath.Join(root, "current"))
		if e != nil {
			t.Fatal(e)
		}
		s, e := OpenStore(root, filepath.Join(root, ptr, "sintet"))
		if e != nil {
			t.Fatal(e)
		}
		return s
	}
	store = open()
	if e = testClient.Stage(t.Context(), tp, store, nil); e == nil {
		t.Fatal("implicit cross-channel update allowed")
	}
	for _, mutate := range []func(*Release){func(p *Release) { p.Channel = "alpha" }, func(p *Release) { p.Platform = "windows" }, func(p *Release) { p.Version = "1.1.28-alpha11" }, func(p *Release) { p.URL = OfficialBase + "/Sintet-1.1.28-test1-linux-x86_64.tar.gz" }, func(p *Release) { p.URL += "?x=1" }} {
		bad := tp
		mutate(&bad)
		if _, e := testClient.Parse(signed(priv, bad)); e == nil {
			t.Fatal("invalid signed TEST accepted")
		}
	}
	if _, e := alpha.Parse(testManifest); e == nil {
		t.Fatal("TEST manifest accepted by alpha")
	}
	oldPtr, _ := os.Readlink(filepath.Join(root, "current"))
	if e = testClient.StageSwitch(t.Context(), tp, store, func(int64, int64) { authorized = false }); e == nil {
		t.Fatal("revoked badge installed TEST")
	}
	if ptr, _ := os.Readlink(filepath.Join(root, "current")); ptr != oldPtr {
		t.Fatal("revoked badge changed current")
	}
	entries, _ := os.ReadDir(filepath.Join(root, "releases"))
	for _, ent := range entries {
		if strings.Contains(ent.Name(), "-test") {
			t.Fatal("revoked staged TEST escaped")
		}
	}
	authorized = true
	testClient.SetSelectionGuard(func() error { return errors.New("account switched") })
	if e = testClient.StageSwitch(t.Context(), tp, store, nil); e == nil {
		t.Fatal("stale account installed TEST")
	}
	testClient.SetSelectionGuard(nil)
	if e = testClient.StageSwitch(t.Context(), tp, store, nil); e != nil {
		t.Fatal(e)
	}
	store = open()
	if store.CanRollback() || store.Rollback() == nil {
		t.Fatal("cross-channel rollback allowed")
	}
	setTest("1.1.28-test2")
	if e = testClient.Stage(t.Context(), tp, store, nil); e != nil {
		t.Fatal(e)
	}
	store = open()
	if !store.CanRollback() {
		t.Fatal("same-channel rollback missing")
	}
	if e = store.Rollback(); e != nil {
		t.Fatal(e)
	}
	store = open()
	authorized = false
	if e = alpha.Stage(t.Context(), ap, store, nil); e == nil {
		t.Fatal("implicit alpha return allowed")
	}
	if e = alpha.StageSwitch(t.Context(), ap, store, nil); e != nil {
		t.Fatal(e)
	}
	store = open()
	if v, e := store.Current(); e != nil || v != alphaVersion {
		t.Fatal(v, e)
	}
	if store.CanRollback() || store.Rollback() == nil {
		t.Fatal("returned Alpha can bypass TEST gate via rollback")
	}
}
