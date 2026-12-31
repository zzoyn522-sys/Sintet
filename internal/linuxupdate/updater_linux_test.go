//go:build linux

package linuxupdate

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

func makeFiles(label string) map[string][]byte {
	out := map[string][]byte{}
	var names []string
	for name := range requiredFiles {
		if name != "SHA256SUMS" {
			names = append(names, name)
			out[name] = []byte("fixture " + name + " " + label)
		}
	}
	out["PACKAGE_VERSION"] = []byte(label + "\n")
	sort.Strings(names)
	var hashes strings.Builder
	for _, name := range names {
		fmt.Fprintf(&hashes, "%x  %s\n", sha256.Sum256(out[name]), name)
	}
	out["SHA256SUMS"] = []byte(hashes.String())
	return out
}
func packageBytes(t *testing.T, f map[string][]byte, extra string) []byte {
	t.Helper()
	var b bytes.Buffer
	g := gzip.NewWriter(&b)
	ar := tar.NewWriter(g)
	names := make([]string, 0, len(f))
	for name := range f {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		v := f[name]
		if e := ar.WriteHeader(&tar.Header{Name: name, Mode: 0644, Size: int64(len(v)), Typeflag: tar.TypeReg, Format: tar.FormatUSTAR}); e != nil {
			t.Fatal(e)
		}
		if _, e := ar.Write(v); e != nil {
			t.Fatal(e)
		}
	}
	if extra != "" {
		if e := ar.WriteHeader(&tar.Header{Name: extra, Mode: 0600, Size: 3, Format: tar.FormatUSTAR}); e != nil {
			t.Fatal(e)
		}
		ar.Write([]byte("bad"))
	}
	if e := ar.Close(); e != nil {
		t.Fatal(e)
	}
	if e := g.Close(); e != nil {
		t.Fatal(e)
	}
	return b.Bytes()
}
func initStore(t *testing.T) (string, *Store, string) {
	t.Helper()
	root := filepath.Join(t.TempDir(), "sintet-launcher-alpha")
	if e := os.MkdirAll(filepath.Join(root, "releases"), 0700); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(filepath.Join(root, "owner"), []byte(marker), 0600); e != nil {
		t.Fatal(e)
	}
	f := makeFiles("1.1.28-alpha8")
	d := sha256.Sum256(f["SHA256SUMS"])
	loc := "releases/1.1.28-alpha8-" + hex.EncodeToString(d[:])[:12]
	dir := filepath.Join(root, loc)
	if e := os.Mkdir(dir, 0700); e != nil {
		t.Fatal(e)
	}
	for name, b := range f {
		if e := os.WriteFile(filepath.Join(dir, name), b, requiredFiles[name]); e != nil {
			t.Fatal(e)
		}
	}
	if e := os.Symlink(loc, filepath.Join(root, "current")); e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(root, filepath.Join(dir, "sintet"))
	if e != nil {
		t.Fatal(e)
	}
	return root, s, loc
}
func signed(priv ed25519.PrivateKey, r Release) []byte {
	raw, _ := json.Marshal(r)
	wire, _ := json.Marshal(envelope{base64.StdEncoding.EncodeToString(raw), base64.StdEncoding.EncodeToString(ed25519.Sign(priv, raw))})
	return wire
}

func TestSignedLinuxUpdateEndToEndAndRollback(t *testing.T) {
	root, s, old := initStore(t)
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	archive := packageBytes(t, makeFiles("1.1.28-alpha9"), "")
	var metadata []byte
	var payload Release
	serv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/linux/alpha/latest.json" {
			w.Write(metadata)
			return
		}
		if r.URL.Path == "/linux/alpha/Sintet-1.1.28-alpha9-linux-x86_64.tar.gz" {
			w.Write(archive)
			return
		}
		http.NotFound(w, r)
	}))
	defer serv.Close()
	base := serv.URL + "/linux/alpha"
	c := newClient(pub, base)
	payload = Release{Schema: 1, Platform: "linux", Arch: "amd64", Channel: "alpha", Version: "1.1.28-alpha9", URL: base + "/Sintet-1.1.28-alpha9-linux-x86_64.tar.gz", SHA256: fmt.Sprintf("%x", sha256.Sum256(archive)), Size: int64(len(archive))}
	metadata = signed(priv, payload)
	r, e := c.Check(context.Background())
	if e != nil || r.Version != payload.Version {
		t.Fatalf("offer %v: %v", r, e)
	}
	var progress int64
	if e = c.Stage(context.Background(), r, s, func(n, total int64) {
		if n > total {
			t.Fatal("bad progress")
		}
		progress = n
	}); e != nil {
		t.Fatal(e)
	}
	if progress != payload.Size {
		t.Fatal("incorrect progress")
	}
	cur, e := os.Readlink(filepath.Join(root, "current"))
	if e != nil || cur == old {
		t.Fatal("not switched")
	}
	if prev, _ := os.Readlink(filepath.Join(root, "previous")); prev != old {
		t.Fatal("previous not retained")
	}
	// Helper can only reopen the verified new release from the old executable.
	restart, e := OpenRelaunchStore(root, filepath.Join(root, old, "sintet"))
	if e != nil {
		t.Fatal(e)
	}
	if target, e := restart.RelaunchTarget(); e != nil || target != filepath.Join(root, cur, "sintet") {
		t.Fatal("invalid restart target")
	}
	if e = c.Stage(context.Background(), r, s, nil); e == nil {
		t.Fatal("stale executable may apply")
	}
	active, e := OpenStore(root, filepath.Join(root, cur, "sintet"))
	if e != nil || !active.CanRollback() {
		t.Fatal("no valid rollback")
	}
	if e = active.Rollback(); e != nil {
		t.Fatal(e)
	}
	if ptr, _ := os.Readlink(filepath.Join(root, "current")); ptr != old {
		t.Fatal("rollback failed")
	}
}

func TestLinuxUpdateRejectsTamperAndArchiveTraversal(t *testing.T) {
	root, s, old := initStore(t)
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	var metadata, archive []byte
	serv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "latest.json") {
			w.Write(metadata)
		} else {
			w.Write(archive)
		}
	}))
	defer serv.Close()
	base := serv.URL
	c := newClient(pub, base)
	p := Release{Schema: 1, Platform: "linux", Arch: "amd64", Channel: "alpha", Version: "1.1.28-alpha9", URL: base + "/Sintet-1.1.28-alpha9-linux-x86_64.tar.gz"}
	update := func(b []byte) {
		archive = b
		p.SHA256 = fmt.Sprintf("%x", sha256.Sum256(b))
		p.Size = int64(len(b))
		metadata = signed(priv, p)
	}
	check := func() {
		if ptr, _ := os.Readlink(filepath.Join(root, "current")); ptr != old {
			t.Fatal("current changed on invalid input")
		}
		if _, e := os.Stat(filepath.Join(root, "outside")); !os.IsNotExist(e) {
			t.Fatal("unexpected extraction")
		}
	}
	f := makeFiles(p.Version)
	update(packageBytes(t, f, "../outside"))
	if e := c.Stage(context.Background(), p, s, nil); e == nil {
		t.Fatal("traversal accepted")
	}
	check()
	update(packageBytes(t, f, ""))
	archive[0] ^= 1
	if e := c.Stage(context.Background(), p, s, nil); e == nil {
		t.Fatal("digest mismatch accepted")
	}
	check()
	update(append(packageBytes(t, f, ""), []byte("trailing")...))
	if e := c.Stage(context.Background(), p, s, nil); e == nil {
		t.Fatal("trailing data accepted")
	}
	check()
	update(packageBytes(t, f, ""))
	var env envelope
	json.Unmarshal(metadata, &env)
	env.Signature = base64.StdEncoding.EncodeToString(make([]byte, 64))
	metadata, _ = json.Marshal(env)
	if _, e := c.Check(context.Background()); e == nil {
		t.Fatal("forged signature accepted")
	}
	p.Platform = "windows"
	metadata = signed(priv, p)
	if _, e := c.Check(context.Background()); e == nil {
		t.Fatal("cross-platform release accepted")
	}
	p.Platform = "linux"
	p.URL = base + "/wrong.exe"
	metadata = signed(priv, p)
	if _, e := c.Check(context.Background()); e == nil {
		t.Fatal("invalid artifact path accepted")
	}
	check()
}

func TestAlphaVersionOrdering(t *testing.T) {
	for _, pair := range [][2]string{{"1.1.28-alpha10", "1.1.28-alpha9"}, {"1.1.29-alpha1", "1.1.28-alpha99"}} {
		if !Newer(pair[0], pair[1]) {
			t.Fatal(pair)
		}
	}
	for _, pair := range [][2]string{{"1.1.28-alpha8", "1.1.28-alpha8"}, {"1.1.28-alpha7", "1.1.28-alpha8"}, {"1.1.28-alpha09", "1.1.28-alpha8"}, {"2.0.0", "1.1.28-alpha8"}} {
		if Newer(pair[0], pair[1]) {
			t.Fatal(pair)
		}
	}
}
