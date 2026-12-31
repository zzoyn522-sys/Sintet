// Package linuxupdate implements the isolated, signed Linux Alpha release protocol.
package linuxupdate

import (
	"archive/tar"
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	OfficialBase       = "https://sintet-updates.zzoyn522.workers.dev/linux/alpha"
	TestBase           = "https://sintet-identity.zzoyn522.workers.dev/api/launcher/update/linux/test"
	MaxArchive   int64 = 350 << 20
	MaxUnpacked  int64 = 500 << 20
	maxMetadata        = 64 << 10
)

var (
	ErrMissing     = errors.New("no signed Linux Alpha release has been published")
	ErrUnsupported = errors.New("Install the Linux Alpha package with manage.py install to enable updates.")
	labelPattern   = regexp.MustCompile(`^(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})\.(0|[1-9][0-9]{0,8})-(alpha|test)([1-9][0-9]{0,8})$`)
	digestPattern  = regexp.MustCompile(`^[a-f0-9]{64}$`)
)

type Release struct {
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

type Client struct {
	public       ed25519.PublicKey
	base         string
	channel      string
	http         *http.Client
	privateOffer func(context.Context) ([]byte, error)
	privateAsset func(context.Context, string) (*http.Response, error)
	guard        func() error
}

func New(publicHex string) (*Client, error) {
	p, e := hex.DecodeString(publicHex)
	if e != nil || len(p) != ed25519.PublicKeySize {
		return nil, errors.New("invalid release trust root")
	}
	return newClient(ed25519.PublicKey(p), OfficialBase), nil
}
func newClient(p ed25519.PublicKey, base string) *Client {
	return &Client{public: append(ed25519.PublicKey(nil), p...), base: base, channel: "alpha", http: &http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

// TEST manifests and artifacts use the account service; bearer tokens stay in
// the identity client and are never sent to the public update host.
func NewTest(publicHex string, offer func(context.Context) ([]byte, error), asset func(context.Context, string) (*http.Response, error)) (*Client, error) {
	p, e := hex.DecodeString(publicHex)
	if e != nil || len(p) != ed25519.PublicKeySize || offer == nil || asset == nil {
		return nil, errors.New("invalid TEST update client")
	}
	return &Client{public: ed25519.PublicKey(p), base: TestBase, channel: "test", privateOffer: offer, privateAsset: asset}, nil
}

func components(s string) ([4]int, bool) {
	var out [4]int
	m := labelPattern.FindStringSubmatch(s)
	if m == nil {
		return out, false
	}
	for i, text := range []string{m[1], m[2], m[3], m[5]} {
		v, e := strconv.Atoi(text)
		if e != nil {
			return out, false
		}
		out[i] = v
	}
	return out, true
}

// VersionChannel validates the package label and identifies its isolated feed.
func VersionChannel(version string) string {
	m := labelPattern.FindStringSubmatch(version)
	if m == nil {
		return ""
	}
	return m[4]
}

func Newer(candidate, current string) bool {
	if VersionChannel(candidate) == "" || VersionChannel(candidate) != VersionChannel(current) {
		return false
	}
	a, ok := components(candidate)
	b, bok := components(current)
	if !ok || !bok {
		return false
	}
	for i, v := range a {
		if v != b[i] {
			return v > b[i]
		}
	}
	return false
}

// A legacy official release cannot interpret a TEST previous pointer. Only
// explicit switches involving the first channel-aware official Alpha are safe.
const FirstChannelAwareAlpha = "1.1.28-alpha11"

func CanSwitch(candidate, current string) bool {
	a, b := VersionChannel(candidate), VersionChannel(current)
	if a == "" || b == "" || a == b {
		return false
	}
	alpha := candidate
	if b == "alpha" {
		alpha = current
	}
	return alpha == FirstChannelAwareAlpha || Newer(alpha, FirstChannelAwareAlpha)
}

func (c *Client) valid(r Release) bool {
	if VersionChannel(r.Version) != c.channel {
		return false
	}
	if r.Schema != 1 || r.Platform != "linux" || r.Arch != "amd64" || r.Channel != c.channel || r.Size < 1 || r.Size > MaxArchive || !digestPattern.MatchString(r.SHA256) {
		return false
	}
	return r.URL == c.base+"/Sintet-"+r.Version+"-linux-x86_64.tar.gz"
}

// Decode rejects duplicate keys as well as unknown fields/trailing values.
func decodeStrict(data []byte, dest any) error {
	d := json.NewDecoder(bytes.NewReader(data))
	t, e := d.Token()
	if e != nil || t != json.Delim('{') {
		return errors.New("invalid update JSON")
	}
	seen := map[string]bool{}
	for d.More() {
		k, e := d.Token()
		if e != nil {
			return e
		}
		key, ok := k.(string)
		if !ok || key != strings.ToLower(key) || seen[key] {
			return errors.New("duplicate or invalid update field")
		}
		seen[key] = true
		var ignored json.RawMessage
		if e = d.Decode(&ignored); e != nil {
			return e
		}
	}
	if _, e = d.Token(); e != nil {
		return e
	}
	if _, e = d.Token(); e != io.EOF {
		return errors.New("trailing update JSON")
	}
	d = json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	return d.Decode(dest)
}
func (c *Client) Parse(data []byte) (Release, error) {
	var w envelope
	var r Release
	if len(data) > maxMetadata || decodeStrict(data, &w) != nil {
		return r, errors.New("invalid Linux update envelope")
	}
	raw, e := base64.StdEncoding.Strict().DecodeString(w.Payload)
	if e != nil {
		return r, e
	}
	sig, e := base64.StdEncoding.Strict().DecodeString(w.Signature)
	if e != nil || len(sig) != ed25519.SignatureSize || !ed25519.Verify(c.public, raw, sig) {
		return r, errors.New("Linux release signature verification failed")
	}
	if e = decodeStrict(raw, &r); e != nil || !c.valid(r) {
		return Release{}, errors.New("invalid signed Linux release metadata")
	}
	return r, nil
}
func (c *Client) Check(ctx context.Context) (Release, error) {
	ctx, cancel := context.WithTimeout(ctx, 18*time.Second)
	defer cancel()
	if c.channel == "test" {
		raw, e := c.privateOffer(ctx)
		if e != nil {
			return Release{}, e
		}
		if len(raw) == 0 || string(raw) == "null" {
			return Release{}, ErrMissing
		}
		return c.Parse(raw)
	}
	req, e := http.NewRequestWithContext(ctx, "GET", c.base+"/latest.json", nil)
	if e != nil {
		return Release{}, e
	}
	res, e := c.http.Do(req)
	if e != nil {
		return Release{}, e
	}
	defer res.Body.Close()
	if res.StatusCode == 404 {
		return Release{}, ErrMissing
	}
	if res.StatusCode != 200 {
		return Release{}, fmt.Errorf("Linux update feed: HTTP %d", res.StatusCode)
	}
	raw, e := io.ReadAll(io.LimitReader(res.Body, maxMetadata+1))
	if e != nil {
		return Release{}, e
	}
	return c.Parse(raw)
}

// Stage downloads only the previously verified release. The caller keeps the
// signed release in memory and re-checks the latest offer before calling.
func (c *Client) Stage(ctx context.Context, r Release, store *Store, progress func(int64, int64)) error {
	return c.stage(ctx, r, store, false, progress)
}

// StageSwitch can only be requested by the explicit channel-switch UI flow.
func (c *Client) StageSwitch(ctx context.Context, r Release, store *Store, progress func(int64, int64)) error {
	return c.stage(ctx, r, store, true, progress)
}

// SetSelectionGuard is set once by the caller before staging. It rejects stale
// account/channel state without exposing account credentials in this package.
func (c *Client) SetSelectionGuard(guard func() error) { c.guard = guard }
func (c *Client) checkGuard() error {
	if c.guard != nil {
		return c.guard()
	}
	return nil
}

func sameOffer(a, b Release) bool {
	return a.Channel == b.Channel && a.Version == b.Version && a.SHA256 == b.SHA256 && a.Size == b.Size && a.URL == b.URL
}

func (c *Client) stage(ctx context.Context, r Release, store *Store, switchChannel bool, progress func(int64, int64)) error {
	if !c.valid(r) {
		return errors.New("invalid Linux update")
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Minute)
	defer cancel()
	// Recheck signed metadata, not a frontend-supplied release struct.
	if e := c.checkGuard(); e != nil {
		return e
	}
	confirmed, e := c.Check(ctx)
	if e != nil {
		return e
	}
	if !sameOffer(confirmed, r) {
		return errors.New("Linux release changed; check updates again")
	}
	current, e := store.Current()
	if e != nil {
		return e
	}
	if (!switchChannel && !Newer(r.Version, current)) || (switchChannel && !CanSwitch(r.Version, current)) {
		return errors.New("invalid Linux release update or channel transition")
	}
	if e := c.checkGuard(); e != nil {
		return e
	}
	var res *http.Response
	if c.channel == "test" {
		res, e = c.privateAsset(ctx, r.Version)
	} else {
		var req *http.Request
		req, e = http.NewRequestWithContext(ctx, "GET", r.URL, nil)
		if e == nil {
			res, e = c.http.Do(req)
		}
	}
	if e != nil {
		return e
	}
	if res == nil || res.Body == nil {
		return errors.New("invalid Linux update response")
	}
	defer res.Body.Close()
	if res.StatusCode != 200 || (res.ContentLength >= 0 && res.ContentLength != r.Size) {
		return errors.New("Linux update response mismatch")
	}

	a, e := os.CreateTemp(store.root, ".archive-")
	if e != nil {
		return e
	}
	defer os.Remove(a.Name())
	defer a.Close()
	h := sha256.New()
	buf := make([]byte, 64<<10)
	var written int64
	src := io.LimitReader(res.Body, r.Size+1)
	for {
		n, e := src.Read(buf)
		if n > 0 {
			written += int64(n)
			if written > r.Size {
				return errors.New("archive too large")
			}
			if _, x := a.Write(buf[:n]); x != nil {
				return x
			}
			h.Write(buf[:n])
			if progress != nil {
				progress(written, r.Size)
			}
		}
		if e == io.EOF {
			break
		}
		if e != nil {
			return e
		}
	}
	if written != r.Size || hex.EncodeToString(h.Sum(nil)) != r.SHA256 {
		return errors.New("Linux archive checksum mismatch")
	}
	if e = a.Sync(); e != nil {
		return e
	}
	if _, e = a.Seek(0, io.SeekStart); e != nil {
		return e
	}
	// Recheck immediately before the atomic pointer switch, after extraction.
	beforeSwitch := func() error {
		if e := c.checkGuard(); e != nil {
			return e
		}
		if c.channel == "test" || switchChannel {
			confirmed, e := c.Check(ctx)
			if e != nil {
				return e
			}
			if !sameOffer(confirmed, r) {
				return errors.New("Linux release changed; check updates again")
			}
		}
		return c.checkGuard()
	}
	return store.activate(a, r.Version, switchChannel, beforeSwitch)
}

var requiredFiles = map[string]os.FileMode{"sintet": 0755, "libsintet-glfw.so": 0644, "sintet-overlay-preview": 0755, "Sintet.png": 0644, "linux.md": 0644, "manage.py": 0755, "PACKAGE_VERSION": 0644, "SHA256SUMS": 0644}

func extractArchive(src io.Reader, dest string) error {
	b := bufio.NewReader(src)
	g, e := gzip.NewReader(b)
	if e != nil {
		return e
	}
	defer g.Close()
	g.Multistream(false)
	bound := &io.LimitedReader{R: g, N: MaxUnpacked + 1}
	t := tar.NewReader(bound)
	seen := map[string]bool{}
	for {
		hdr, e := t.Next()
		if e == io.EOF {
			break
		}
		if e != nil {
			return e
		}
		mode, ok := requiredFiles[hdr.Name]
		if !ok || seen[hdr.Name] || hdr.Typeflag != tar.TypeReg || hdr.Linkname != "" || len(hdr.PAXRecords) != 0 || len(hdr.Xattrs) != 0 || hdr.Size < 1 || hdr.Size > MaxUnpacked || hdr.Mode&07000 != 0 {
			return fmt.Errorf("invalid archive member")
		}
		if (hdr.Name == "SHA256SUMS" && hdr.Size > 8192) || (hdr.Name == "PACKAGE_VERSION" && hdr.Size > 128) {
			return errors.New("oversized package metadata")
		}
		seen[hdr.Name] = true
		f, e := os.OpenFile(filepath.Join(dest, hdr.Name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
		if e != nil {
			return e
		}
		_, e = io.CopyN(f, t, hdr.Size)
		if e == nil {
			e = f.Sync()
		}
		closeErr := f.Close()
		if e != nil {
			return e
		}
		if closeErr != nil {
			return closeErr
		}
	}
	if len(seen) != len(requiredFiles) {
		return errors.New("incomplete update archive")
	}
	// Consume zero-only tar padding, check gzip CRC and reject extra gzip streams.
	buf := make([]byte, 4096)
	for {
		n, e := bound.Read(buf)
		for _, v := range buf[:n] {
			if v != 0 {
				return errors.New("nonzero trailing archive data")
			}
		}
		if bound.N <= 0 {
			return errors.New("expanded archive too large")
		}
		if e == io.EOF {
			break
		}
		if e != nil {
			return e
		}
	}
	if _, e = b.Peek(1); e != io.EOF {
		return errors.New("trailing compressed data")
	}
	return nil
}
