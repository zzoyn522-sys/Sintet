package main

import (
	"archive/tar"
	"compress/gzip"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

const fixtureVersion = "1.1.28-alpha10"

func archiveFixture(t *testing.T, version string, modify func(map[string][]byte)) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "fixture.tar.gz")
	f, e := os.Create(p)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	gz := gzip.NewWriter(f)
	tr := tar.NewWriter(gz)
	files := map[string][]byte{}
	for n := range members {
		if n != "SHA256SUMS" {
			files[n] = []byte("test-" + n)
		}
	}
	files["PACKAGE_VERSION"] = []byte(version + "\n")
	var lines []string
	for n, b := range files {
		sum := sha256.Sum256(b)
		lines = append(lines, fmt.Sprintf("%x  %s", sum, n))
	}
	sort.Strings(lines)
	files["SHA256SUMS"] = []byte(strings.Join(lines, "\n") + "\n")
	if modify != nil {
		modify(files)
	}
	for n, b := range files {
		if e = tr.WriteHeader(&tar.Header{Name: n, Mode: 0644, Size: int64(len(b))}); e != nil {
			t.Fatal(e)
		}
		if _, e = tr.Write(b); e != nil {
			t.Fatal(e)
		}
	}
	if e = tr.Close(); e != nil {
		t.Fatal(e)
	}
	if e = gz.Close(); e != nil {
		t.Fatal(e)
	}
	if e = f.Close(); e != nil {
		t.Fatal(e)
	}
	return p
}
func TestSignedAlphaArchive(t *testing.T) {
	p := archiveFixture(t, fixtureVersion, nil)
	sum, n, e := inspectArchive(p, fixtureVersion)
	if e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(p)
	if e != nil {
		t.Fatal(e)
	}
	want := sha256.Sum256(b)
	if sum != hex.EncodeToString(want[:]) || n != int64(len(b)) {
		t.Fatal("wrong archive hash or size")
	}
	pub, key, e := ed25519.GenerateKey(rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	original := release{1, "linux", "amd64", "alpha", fixtureVersion, assetURL(fixtureVersion), sum, n, []string{"works"}}
	signed, e := sign(original, key)
	if e != nil {
		t.Fatal(e)
	}
	got, e := verify(signed, pub)
	if e != nil || got.SHA256 != sum || got.Size != n || got.URL != original.URL {
		t.Fatal(got, e)
	}
	var env envelope
	if e = json.Unmarshal(signed, &env); e != nil {
		t.Fatal(e)
	}
	env.Payload = "e30="
	tampered, _ := json.Marshal(env)
	if _, e = verify(tampered, pub); e == nil {
		t.Fatal("modified signed bytes accepted")
	}
}
func TestLinuxAlphaSeparation(t *testing.T) {
	p := release{1, "linux", "amd64", "alpha", fixtureVersion, assetURL(fixtureVersion), strings.Repeat("0", 64), 4, nil}
	for _, mutate := range []func(*release){
		func(p *release) { p.Platform = "windows" }, func(p *release) { p.Arch = "arm64" }, func(p *release) { p.Channel = "stable" },
		func(p *release) { p.Schema = 2 }, func(p *release) { p.Version = "1.1.28-alpha08" }, func(p *release) { p.Version = "1.1.28-alpha0" },
		func(p *release) { p.URL = "https://sintet-updates.zzoyn522.workers.dev/stable/Sintet-2.0.1.57.exe" },
		func(p *release) { p.URL += "?other" }, func(p *release) { p.Size = 0 }, func(p *release) { p.Size = maxArchive + 1 }, func(p *release) { p.SHA256 = strings.Repeat("A", 64) },
	} {
		bad := p
		mutate(&bad)
		if validRelease(bad) {
			t.Fatalf("invalid release accepted %+v", bad)
		}
	}
	if !validRelease(p) || compareVersion("1.1.28-alpha10", "1.1.28-alpha9") <= 0 || compareVersion("1.1.29-alpha1", "1.1.28-alpha100") <= 0 || compareVersion("1.1.28-alpha9", fixtureVersion) >= 0 || compareVersion(fixtureVersion, fixtureVersion) != 0 {
		t.Fatal("invalid version order")
	}
}
func TestAlphaArchiveRejectsCorruption(t *testing.T) {
	for _, mutate := range []func(map[string][]byte){
		func(m map[string][]byte) { m["sintet"] = []byte("changed") },
		func(m map[string][]byte) { delete(m, "manage.py") },
		func(m map[string][]byte) { m["../escape"] = []byte("evil") },
		func(m map[string][]byte) { m["PACKAGE_VERSION"] = []byte("1.1.28-alpha7") },
	} {
		p := archiveFixture(t, fixtureVersion, mutate)
		if _, _, e := inspectArchive(p, fixtureVersion); e == nil {
			t.Fatal("unsafe archive signed")
		}
	}
}
func TestKeyAndManifestNeverOverwrite(t *testing.T) {
	p := filepath.Join(t.TempDir(), "key.pem")
	key, e := keyFrom(p, true)
	if e != nil {
		t.Fatal(e)
	}
	again, e := keyFrom(p, true)
	if e != nil || string(key) != string(again) {
		t.Fatal("key overwritten")
	}
	if e := writeNew(p, []byte("bad"), 0600); e == nil {
		t.Fatal("overwrote an existing file")
	}
}

func TestSignedTestArchiveSeparation(t *testing.T) {
	const testVersion = "1.1.28-test1"
	archive := archiveFixture(t, testVersion, nil)
	sum, n, e := inspectArchive(archive, testVersion)
	if e != nil {
		t.Fatal(e)
	}
	pub, key, e := ed25519.GenerateKey(rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	p := release{1, "linux", "amd64", "test", testVersion, assetURL(testVersion), sum, n, nil}
	const url = "https://sintet-identity.zzoyn522.workers.dev/api/launcher/update/linux/test/Sintet-1.1.28-test1-linux-x86_64.tar.gz"
	if p.URL != url {
		t.Fatalf("unexpected test URL %s", p.URL)
	}
	signed, e := sign(p, key)
	if e != nil {
		t.Fatal(e)
	}
	got, e := verify(signed, pub)
	if e != nil || got.Channel != "test" || got.Version != testVersion || got.URL != url || got.SHA256 != sum || got.Size != n {
		t.Fatal(got, e)
	}
	for _, mutate := range []func(*release){
		func(p *release) { p.Channel = "alpha" },
		func(p *release) { p.Version = "1.1.28-alpha10" },
		func(p *release) { p.Version = "1.1.28-test01" },
		func(p *release) { p.Version = "1.1.28-test0" },
		func(p *release) { p.Version = "1.1.28-test1000000000" },
		func(p *release) { p.URL = origin + "/linux/alpha/" + assetName(testVersion) },
		func(p *release) { p.URL = url + "?x=1" },
		func(p *release) { p.URL = strings.Replace(url, "https:", "http:", 1) },
	} {
		bad := p
		mutate(&bad)
		if _, e = sign(bad, key); e == nil {
			t.Fatalf("accepted invalid TEST release: %+v", bad)
		}
	}
	if _, _, e = inspectArchive(archive, fixtureVersion); e == nil {
		t.Fatal("TEST archive accepted as Alpha")
	}
	if !canAdvance("test", "1.1.28-test10", "1.1.28-test9") || !canAdvance("alpha", "1.1.28-alpha10", "1.1.28-alpha9") {
		t.Fatal("valid update rejected")
	}
	if canAdvance("test", "1.1.28-test1", "1.1.28-test1") || canAdvance("test", "1.1.28-test1", "1.1.28-test2") || canAdvance("test", "1.1.28-test10", "1.1.28-alpha9") || canAdvance("alpha", "1.1.28-alpha10", "1.1.28-test9") {
		t.Fatal("equal/older/cross-channel previous accepted")
	}
}
func TestSignerCLIHelper(t *testing.T) {
	if os.Getenv("SINTET_SIGNER_FIXTURE_HELPER") != "1" {
		return
	}
	for i, arg := range os.Args {
		if arg == "--" {
			os.Args = append([]string{"update-release-linux"}, os.Args[i+1:]...)
			flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ExitOnError)
			main()
			os.Exit(0)
		}
	}
	t.Fatal("missing fixture CLI args")
}
func TestSignerCLIExplicitChannelAndPrevious(t *testing.T) {
	dir := t.TempDir()
	fixtureKey := filepath.Join(dir, "fixture.pem")
	if _, e := keyFrom(fixtureKey, true); e != nil {
		t.Fatal(e)
	}
	run := func(ok bool, args ...string) {
		t.Helper()
		cmd := exec.Command(os.Args[0], append([]string{"-test.run=^TestSignerCLIHelper$", "--", "-key", fixtureKey}, args...)...)
		cmd.Env = append(os.Environ(), "SINTET_SIGNER_FIXTURE_HELPER=1")
		out, e := cmd.CombinedOutput()
		if (e == nil) != ok {
			t.Fatalf("CLI unexpected result %v %s: %v %s", ok, args, e, out)
		}
	}
	alpha := archiveFixture(t, fixtureVersion, nil)
	alphaHead := filepath.Join(dir, "alpha.json")
	run(true, "-version", fixtureVersion, "-archive", alpha, "-manifest", alphaHead)
	test1 := "1.1.28-test1"
	testArchive := archiveFixture(t, test1, nil)
	testHead := filepath.Join(dir, "test1.json")
	run(false, "-version", test1, "-archive", testArchive, "-manifest", testHead)
	if _, e := os.Stat(testHead); !os.IsNotExist(e) {
		t.Fatal("implicit TEST wrote manifest")
	}
	run(false, "-channel", "test", "-version", test1, "-archive", testArchive, "-manifest", testHead, "-previous-manifest", alphaHead)
	run(true, "-channel", "test", "-version", test1, "-archive", testArchive, "-manifest", testHead)
	run(false, "-verify", testHead)
	run(true, "-channel", "test", "-verify", testHead, "-archive", testArchive)
	test2 := "1.1.28-test2"
	nextArchive := archiveFixture(t, test2, nil)
	nextHead := filepath.Join(dir, "test2.json")
	run(false, "-channel", "test", "-version", test1, "-archive", testArchive, "-manifest", nextHead, "-previous-manifest", testHead)
	run(true, "-channel", "test", "-version", test2, "-archive", nextArchive, "-manifest", nextHead, "-previous-manifest", testHead)
	run(false, "-version", fixtureVersion, "-archive", alpha, "-manifest", filepath.Join(dir, "wrong.json"), "-previous-manifest", testHead)
	run(true, "-verify", alphaHead, "-archive", alpha)
}
