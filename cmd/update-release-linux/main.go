// Command update-release-linux produces/verifies signed Linux Alpha and TEST updates.
// It never publishes, reads remote state, or locates keys automatically.
package main

import (
	"archive/tar"
	"compress/gzip"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

const maxArchive = 350 << 20
const maxExpanded = 500 << 20
const origin = "https://sintet-updates.zzoyn522.workers.dev"
const testOrigin = "https://sintet-identity.zzoyn522.workers.dev/api/launcher/update/linux/test/"

var versionRE = regexp.MustCompile("^(0|[1-9][0-9]{0,8})\\.(0|[1-9][0-9]{0,8})\\.(0|[1-9][0-9]{0,8})-(alpha|test)([1-9][0-9]{0,8})$")
var hashRE = regexp.MustCompile("^[a-f0-9]{64}$")
var lineRE = regexp.MustCompile("^([a-f0-9]{64})  ([a-zA-Z0-9_.-]+)$")
var members = map[string]bool{"sintet": true, "libsintet-glfw.so": true, "sintet-overlay-preview": true, "Sintet.png": true, "linux.md": true, "manage.py": true, "PACKAGE_VERSION": true, "SHA256SUMS": true}

type release struct {
	Schema   int      `json:"schema"`
	Platform string   `json:"platform"`
	Arch     string   `json:"arch"`
	Channel  string   `json:"channel"`
	Version  string   `json:"version"`
	URL      string   `json:"url"`
	SHA256   string   `json:"sha256"`
	Size     int64    `json:"size"`
	Notes    []string `json:"notes,omitempty"`
}
type envelope struct {
	Payload   string `json:"payload"`
	Signature string `json:"signature"`
}

func assetName(version string) string { return "Sintet-" + version + "-linux-x86_64.tar.gz" }
func releaseChannelLabel(channel string) string {
	if channel == "test" {
		return "TEST"
	}
	return "Alpha"
}
func versionChannel(version string) string {
	match := versionRE.FindStringSubmatch(version)
	if match == nil {
		return ""
	}
	return match[4]
}
func assetURL(version string) string {
	switch versionChannel(version) {
	case "alpha":
		return origin + "/linux/alpha/" + assetName(version)
	case "test":
		return testOrigin + assetName(version)
	default:
		return ""
	}
}
func validRelease(p release) bool {
	if p.Schema != 1 || p.Platform != "linux" || p.Arch != "amd64" || (p.Channel != "alpha" && p.Channel != "test") ||
		versionChannel(p.Version) != p.Channel || p.URL != assetURL(p.Version) || !hashRE.MatchString(p.SHA256) ||
		p.Size < 1 || p.Size > maxArchive || len(p.Notes) > 32 {
		return false
	}
	for _, n := range p.Notes {
		if len(n) > 512 {
			return false
		}
	}
	return true
}

func compareVersion(a, b string) int {
	x, y := versionRE.FindStringSubmatch(a), versionRE.FindStringSubmatch(b)
	if x == nil || y == nil || x[4] != y[4] {
		return 0
	}
	for _, i := range []int{1, 2, 3, 5} {
		u, _ := strconv.Atoi(x[i])
		v, _ := strconv.Atoi(y[i])
		if u < v {
			return -1
		}
		if u > v {
			return 1
		}
	}
	return 0
}

func canAdvance(channel, candidate, previous string) bool {
	return (channel == "alpha" || channel == "test") && versionChannel(candidate) == channel && versionChannel(previous) == channel && compareVersion(candidate, previous) > 0
}
func readSmall(path string, n int64) ([]byte, error) {
	f, e := os.Open(path)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil {
		return nil, e
	}
	if !st.Mode().IsRegular() || st.Size() > n {
		return nil, errors.New("invalid or oversized file")
	}
	b, e := io.ReadAll(io.LimitReader(f, n+1))
	if e != nil {
		return nil, e
	}
	if int64(len(b)) > n {
		return nil, errors.New("file grew while reading")
	}
	return b, nil
}

func keyFrom(path string, init bool) (ed25519.PrivateKey, error) {
	b, e := readSmall(path, 4096)
	if e == nil {
		block, _ := pem.Decode(b)
		if block == nil || block.Type != "SINTET ED25519 PRIVATE KEY" || len(block.Bytes) != ed25519.PrivateKeySize {
			return nil, errors.New("invalid Sintet Ed25519 key")
		}
		return ed25519.PrivateKey(block.Bytes), nil
	}
	if !init || !os.IsNotExist(e) {
		return nil, e
	}
	_, key, e := ed25519.GenerateKey(rand.Reader)
	if e != nil {
		return nil, e
	}
	if e = writeNew(path, pem.EncodeToMemory(&pem.Block{Type: "SINTET ED25519 PRIVATE KEY", Bytes: key}), 0600); e != nil {
		return nil, e
	}
	return key, nil
}

func writeNew(path string, data []byte, mode os.FileMode) error {
	// O_EXCL ensures even an existing production key or release manifest is not replaced.
	if e := os.MkdirAll(filepath.Dir(path), 0700); e != nil {
		return e
	}
	f, e := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if e != nil {
		return e
	}
	_, e = f.Write(data)
	closeErr := f.Close()
	if e != nil {
		return e
	}
	return closeErr
}

func sign(p release, key ed25519.PrivateKey) ([]byte, error) {
	if !validRelease(p) {
		return nil, errors.New("invalid Linux release metadata")
	}
	raw, e := json.Marshal(p)
	if e != nil {
		return nil, e
	}
	b, e := json.MarshalIndent(envelope{base64.StdEncoding.EncodeToString(raw), base64.StdEncoding.EncodeToString(ed25519.Sign(key, raw))}, "", "  ")
	return append(b, '\n'), e
}

func verify(data []byte, key ed25519.PublicKey) (release, error) {
	var p release
	var env envelope
	if len(data) > 64<<10 || json.Unmarshal(data, &env) != nil {
		return p, errors.New("invalid envelope")
	}
	raw, e := base64.StdEncoding.Strict().DecodeString(env.Payload)
	if e != nil {
		return p, e
	}
	sig, e := base64.StdEncoding.Strict().DecodeString(env.Signature)
	if e != nil || !ed25519.Verify(key, raw, sig) {
		return p, errors.New("signature verification failed")
	}
	if e = json.Unmarshal(raw, &p); e != nil || !validRelease(p) {
		return p, errors.New("invalid signed Linux release metadata")
	}
	return p, nil
}

// Hash exactly the compressed bytes the client will receive and validate the
// self-contained archive. Do not extract it, trust arbitrary paths or execute
// payload code during signing.
func inspectArchive(path, version string) (string, int64, error) {
	if !versionRE.MatchString(version) {
		return "", 0, errors.New("invalid version")
	}
	f, e := os.Open(path)
	if e != nil {
		return "", 0, e
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil {
		return "", 0, e
	}
	if !st.Mode().IsRegular() || st.Size() < 1 || st.Size() > maxArchive {
		return "", 0, errors.New("invalid archive size")
	}
	hash := sha256.New()
	reader := io.TeeReader(io.LimitReader(f, st.Size()+1), hash)
	gz, e := gzip.NewReader(reader)
	if e != nil {
		return "", 0, e
	}
	defer gz.Close()
	tr := tar.NewReader(io.LimitReader(gz, maxExpanded+1))
	sums := map[string]string{}
	var list, ver string
	var expanded int64
	for {
		h, e := tr.Next()
		if e == io.EOF {
			break
		}
		if e != nil {
			return "", 0, e
		}
		if !members[h.Name] || sums[h.Name] != "" || h.Typeflag != tar.TypeReg || h.Size <= 0 || h.Size > maxExpanded-expanded {
			return "", 0, errors.New("unexpected, duplicate or oversized archive member")
		}
		expanded += h.Size
		m := sha256.New()
		if h.Name == "PACKAGE_VERSION" || h.Name == "SHA256SUMS" {
			if h.Size > 8192 {
				return "", 0, errors.New("oversized package metadata")
			}
			b, e := io.ReadAll(io.TeeReader(tr, m))
			if e != nil {
				return "", 0, e
			}
			if h.Name == "PACKAGE_VERSION" {
				ver = strings.TrimSpace(string(b))
			} else {
				list = string(b)
			}
		} else {
			if _, e := io.Copy(m, tr); e != nil {
				return "", 0, e
			}
		}
		sums[h.Name] = hex.EncodeToString(m.Sum(nil))
	}
	// Read through gzip trailer and reject anything following tar's zero blocks.
	// tar.Reader stops at first logical end; only zero padding is legal.
	trailing := io.LimitReader(gz, (1<<20)+1)
	var padding int64
	buf := make([]byte, 4096)
	for {
		n, e := trailing.Read(buf)
		padding += int64(n)
		for _, b := range buf[:n] {
			if b != 0 {
				return "", 0, errors.New("unexpected data after tar end")
			}
		}
		if padding > 1<<20 {
			return "", 0, errors.New("excessive archive padding")
		}
		if e == io.EOF {
			break
		}
		if e != nil {
			return "", 0, e
		}
	}
	if len(sums) != len(members) || ver != version {
		return "", 0, errors.New("missing package members or version mismatch")
	}
	seen := map[string]bool{}
	for _, line := range strings.Split(strings.TrimSuffix(list, "\n"), "\n") {
		match := lineRE.FindStringSubmatch(line)
		if match == nil || match[2] == "SHA256SUMS" || seen[match[2]] || sums[match[2]] != match[1] {
			return "", 0, errors.New("invalid package checksums")
		}
		seen[match[2]] = true
	}
	if len(seen) != len(members)-1 {
		return "", 0, errors.New("incomplete package checksums")
	}
	if n, e := io.Copy(io.Discard, reader); e != nil || n != 0 {
		return "", 0, errors.New("unexpected bytes following gzip stream")
	}
	end, e := f.Stat()
	if e != nil || end.Size() != st.Size() || !end.ModTime().Equal(st.ModTime()) {
		return "", 0, errors.New("archive changed during signing")
	}
	return hex.EncodeToString(hash.Sum(nil)), st.Size(), nil
}

type noteList []string

func (n *noteList) String() string     { return strings.Join(*n, "; ") }
func (n *noteList) Set(v string) error { *n = append(*n, v); return nil }
func main() {
	path := flag.String("key", "", "explicit Ed25519 PEM private key")
	init := flag.Bool("init-key", false, "generate test key exclusively if path missing")
	public := flag.Bool("public-key", false, "print public key")
	version := flag.String("version", "", "release label (1.1.28-alpha10 or 1.1.28-test1)")
	channel := flag.String("channel", "alpha", "release channel (alpha or test; TEST must be explicit)")
	archive := flag.String("archive", "", "portable release archive")
	manifest := flag.String("manifest", "", "new signed manifest path (must not exist)")
	verifyPath := flag.String("verify", "", "existing signed manifest")
	previous := flag.String("previous-manifest", "", "optional preceding signed Linux head for the same channel; require strictly newer version")
	var notes noteList
	flag.Var(&notes, "note", "optional release note (repeatable)")
	flag.Parse()
	if *channel != "alpha" && *channel != "test" {
		fail(errors.New("invalid release channel; use alpha or test"))
	}
	if *path == "" {
		fail(errors.New("-key is required"))
	}
	key, e := keyFrom(*path, *init)
	if e != nil {
		fail(e)
	}
	pub := key.Public().(ed25519.PublicKey)
	if *public {
		fmt.Print(hex.EncodeToString(pub))
		return
	}
	if *verifyPath != "" {
		b, e := readSmall(*verifyPath, 64<<10)
		if e != nil {
			fail(e)
		}
		p, e := verify(b, pub)
		if e != nil {
			fail(e)
		}
		if p.Channel != *channel {
			fail(errors.New("signed manifest channel does not match -channel"))
		}
		if *archive != "" {
			sum, n, e := inspectArchive(*archive, p.Version)
			if e != nil {
				fail(e)
			}
			if sum != p.SHA256 || n != p.Size {
				fail(errors.New("archive hash or size mismatch"))
			}
		}
		fmt.Printf("Verified Linux %s %s\n", releaseChannelLabel(p.Channel), p.Version)
		return
	}
	if *version == "" || *archive == "" || *manifest == "" {
		fail(errors.New("use -version -archive -manifest to prepare release"))
	}
	if versionChannel(*version) != *channel {
		fail(errors.New("release version suffix does not match -channel"))
	}
	if *previous != "" {
		b, e := readSmall(*previous, 64<<10)
		if e != nil {
			fail(e)
		}
		old, e := verify(b, pub)
		if e != nil {
			fail(e)
		}
		if old.Channel != *channel || !canAdvance(*channel, *version, old.Version) {
			fail(errors.New("previous manifest must be from the same channel and candidate must be strictly newer"))
		}
	}
	sum, size, e := inspectArchive(*archive, *version)
	if e != nil {
		fail(e)
	}
	p := release{1, "linux", "amd64", *channel, *version, assetURL(*version), sum, size, notes}
	b, e := sign(p, key)
	if e != nil {
		fail(e)
	}
	if e = writeNew(*manifest, b, 0644); e != nil {
		fail(e)
	}
	fmt.Printf("Prepared signed Linux %s %s (%d bytes)\n", releaseChannelLabel(p.Channel), p.Version, size)
}
func fail(e error) { fmt.Fprintln(os.Stderr, e); os.Exit(1) }
