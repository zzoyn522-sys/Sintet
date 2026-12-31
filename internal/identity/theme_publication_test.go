package identity

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"image"
	"image/color"
	"image/jpeg"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"sintet/internal/sldcfg"
)

// This fixture intercepts all HTTP calls in memory; it never opens a socket,
// reads saved credentials or publishes to the portal.
type themePublicationFixtureTransport func(*http.Request) (*http.Response, error)

func (f themePublicationFixtureTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestThemePublicationFramingAndAccountScope(t *testing.T) {
	const account = "00000000-0000-4000-8000-000000000001"
	const other = "00000000-0000-4000-8000-000000000002"
	const version = "1.1.28"
	token := strings.Repeat("z", 43) // deterministic, entirely synthetic
	key := ed25519.NewKeyFromSeed(bytes.Repeat([]byte{0x42}, ed25519.SeedSize))
	pack, err := sldcfg.Seal(sldcfg.Package{
		Name: "Alpha8 fixture", Settings: sldcfg.Default(), CreatorVersion: version,
	}, key)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(pack)
	id := hex.EncodeToString(sum[:])
	var previews bytes.Buffer
	var images [][]byte
	for index := 0; index < 3; index++ {
		pix := image.NewRGBA(image.Rect(0, 0, 16, 12))
		for y := 0; y < 12; y++ {
			for x := 0; x < 16; x++ {
				pix.SetRGBA(x, y, color.RGBA{uint8(40 + index*70), uint8(x * 13), uint8(y * 20), 255})
			}
		}
		var encoded bytes.Buffer
		if err = jpeg.Encode(&encoded, pix, &jpeg.Options{Quality: 83}); err != nil {
			t.Fatal(err)
		}
		images = append(images, append([]byte(nil), encoded.Bytes()...))
		if err = binary.Write(&previews, binary.BigEndian, uint32(encoded.Len())); err != nil {
			t.Fatal(err)
		}
		previews.Write(encoded.Bytes())
	}
	client := New("https://unused.example.invalid", "")
	client.ServiceBase = "https://other.example.invalid"
	client.credential = &credential{Account: Account{ID: account, Username: "Fixture"}, Token: token, Expires: time.Now().Add(time.Hour)}
	origin, err := url.Parse(themePortalOrigin())
	if err != nil {
		t.Fatal(err)
	}
	calls, screenshots := 0, 3
	receiptID := id
	redirect := false
	client.HTTP.Transport = themePublicationFixtureTransport(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.URL.Host != origin.Host || r.URL.Scheme != origin.Scheme || r.Method != http.MethodPost ||
			r.Header.Get("Authorization") != "Bearer "+token || r.Header.Get("X-Sintet-Account") != account ||
			r.Header.Get("Content-Type") != "application/octet-stream" {
			t.Fatalf("unexpected theme request scope: %s %s", r.Method, r.URL.Path)
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatal(err)
		}
		defer r.Body.Close()
		var receipt any
		switch r.URL.Path {
		case "/api/account/theme-library":
			if r.URL.RawQuery != "" || !bytes.Equal(body, pack) {
				t.Fatal("theme package bytes changed")
			}
			receipt = SavedTheme{ID: receiptID, Name: "Alpha8 fixture"}
		case "/api/account/theme-library/previews":
			q := r.URL.Query()
			if q.Get("id") != id || q.Get("version") != version || len(q) != 2 {
				t.Fatal("preview request lost package ID or version")
			}
			reader := bytes.NewReader(body)
			for index, expected := range images {
				var n uint32
				if err := binary.Read(reader, binary.BigEndian, &n); err != nil || int(n) != len(expected) {
					t.Fatalf("invalid frame %d length: %d (%v)", index, n, err)
				}
				frame := make([]byte, n)
				if _, err := io.ReadFull(reader, frame); err != nil || !bytes.Equal(frame, expected) {
					t.Fatalf("preview frame %d changed", index)
				}
				if cfg, err := jpeg.DecodeConfig(bytes.NewReader(frame)); err != nil || cfg.Width != 16 || cfg.Height != 12 {
					t.Fatalf("invalid fixture JPEG %d", index)
				}
			}
			if reader.Len() != 0 {
				t.Fatal("additional frame data")
			}
			receipt = map[string]any{"id": receiptID, "screens": screenshots}
		default:
			t.Fatalf("unexpected destination %s", r.URL.Path)
		}
		header := http.Header{"Content-Type": []string{"application/json"}}
		code := http.StatusCreated
		if redirect {
			code = http.StatusTemporaryRedirect
			header.Set("Location", "https://untrusted.example.invalid/upload")
		}
		raw, err := json.Marshal(receipt)
		if err != nil {
			t.Fatal(err)
		}
		return &http.Response{StatusCode: code, Header: header, ContentLength: int64(len(raw)), Body: io.NopCloser(bytes.NewReader(raw)), Request: r}, nil
	})
	ctx := context.Background()
	if err = client.UploadThemePackage(ctx, account, id, pack); err != nil {
		t.Fatal(err)
	}
	if err = client.UploadThemePreviews(ctx, account, id, version, previews.Bytes()); err != nil {
		t.Fatal(err)
	}
	if calls != 2 {
		t.Fatal("expected one package and one preview request", calls)
	}
	screenshots = 2
	if err = client.UploadThemePreviews(ctx, account, id, version, previews.Bytes()); err == nil {
		t.Fatal("accepted partial preview receipt")
	}
	screenshots = 3
	receiptID = strings.Repeat("0", 64)
	if err = client.UploadThemePackage(ctx, account, id, pack); err == nil {
		t.Fatal("accepted wrong package receipt")
	}
	if err = client.UploadThemePreviews(ctx, account, id, version, previews.Bytes()); err == nil {
		t.Fatal("accepted wrong preview receipt")
	}
	receiptID = id
	redirect = true
	before := calls
	if err = client.UploadThemePackage(ctx, account, id, pack); err == nil || calls != before+1 {
		t.Fatal("followed cross-origin redirect or accepted redirect as success")
	}
	redirect = false
	before = calls
	if err = client.UploadThemePreviews(ctx, other, id, version, previews.Bytes()); err == nil || calls != before {
		t.Fatal("wrong account escaped local auth guard")
	}
	client.credential = nil
	if err = client.UploadThemePackage(ctx, account, id, pack); err == nil || calls != before {
		t.Fatal("anonymous request reached transport")
	}
	if err = client.UploadThemePreviews(ctx, account, id, version, previews.Bytes()); err == nil || calls != before {
		t.Fatal("anonymous preview reached transport")
	}
}
