package main

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

type channelRoundTrip func(*http.Request) (*http.Response, error)

func (fn channelRoundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return fn(r) }

func TestPublicChannelPreferenceWithoutAccount(t *testing.T) {
	before := launcherChannel
	launcherChannel = ""
	t.Cleanup(func() { launcherChannel = before })
	root := t.TempDir()
	app := &App{profiles: &profileRoster{root: root}}
	if selectedUpdateChannel(root, "") != "stable" {
		t.Fatal("fresh stable defaults incorrectly")
	}
	if err := app.SetUpdateChannel("beta"); err != nil {
		t.Fatal(err)
	}
	if selectedUpdateChannel(root, "legacy-sintet") != "beta" {
		t.Fatal("public checkbox did not survive account switch")
	}
	if app.SetUpdateChannel("test") == nil {
		t.Fatal("local user entered TEST")
	}
	path := accountUpdateChannelPath(root, "legacy-sintet")
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("test"), 0600); err != nil {
		t.Fatal(err)
	}
	if selectedUpdateChannel(root, "legacy-sintet") != "test" || selectedUpdateChannel(root, "") != "beta" {
		t.Fatal("explicit TEST is not scoped")
	}
	if err := app.SetUpdateChannel("stable"); err != nil || selectedUpdateChannel(root, "") != "stable" {
		t.Fatal("cannot leave beta without a badge", err)
	}
	launcherChannel = "test"
	if selectedUpdateChannel(t.TempDir(), "") != "test" {
		t.Fatal("existing TEST install would silently change feeds")
	}
	launcherChannel = "beta"
	legacy := t.TempDir()
	path = accountUpdateChannelPath(legacy, "legacy-sintet")
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("official"), 0600); err != nil {
		t.Fatal(err)
	}
	if selectedUpdateChannel(legacy, "legacy-sintet") != "stable" || selectedUpdateChannel(legacy, "") != "beta" {
		t.Fatal("legacy official migration failed")
	}
}

func TestSignedPublicChannelFeedIsolation(t *testing.T) {
	pub, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	previousKey, previousTransport := updatePublicKeyHex, http.DefaultTransport
	updatePublicKeyHex = hex.EncodeToString(pub)
	t.Cleanup(func() { updatePublicKeyHex, http.DefaultTransport = previousKey, previousTransport })
	makeManifest := func(build string, beta bool, channel string) string {
		p := updatePayload{Version: build, DisplayVersion: "1.1.25", Channel: channel, Beta: beta,
			URL: "https://sintet-updates.zzoyn522.workers.dev/stable/Sintet-" + build + ".exe", Size: 42, SHA256: strings.Repeat("a", 64)}
		raw, _ := json.Marshal(p)
		out, _ := json.Marshal(signedUpdateEnvelope{Payload: base64.StdEncoding.EncodeToString(raw), Signature: base64.StdEncoding.EncodeToString(ed25519.Sign(key, raw))})
		return string(out)
	}
	stable := makeManifest("2.0.1.51", false, "")
	beta := makeManifest("2.0.1.50", true, "")
	ctx := context.Background()
	for _, tc := range []struct {
		name, channel, latest, legacy, preview, want string
		urls                                         []string
		fail                                         bool
	}{
		{"stable", "stable", stable, "", beta, "2.0.1.51", []string{updateManifestURL}, false},
		{"beta", "beta", stable, "", beta, "2.0.1.50", []string{betaManifestURL}, false},
		{"no beta yet", "beta", stable, "", "", "", []string{betaManifestURL}, false},
		{"beta rejects stable", "beta", "", "", stable, "", []string{betaManifestURL}, true},
		{"stable rejects beta on both aliases", "stable", beta, beta, "", "", []string{updateManifestURL, officialManifestURL}, true},
		{"stable fallback stays stable", "stable", beta, stable, "", "2.0.1.51", []string{updateManifestURL, officialManifestURL}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var visited []string
			http.DefaultTransport = channelRoundTrip(func(r *http.Request) (*http.Response, error) {
				u := r.URL.String()
				visited = append(visited, u)
				var body string
				switch u {
				case updateManifestURL:
					body = tc.latest
				case officialManifestURL:
					body = tc.legacy
				case betaManifestURL:
					body = tc.preview
				}
				response := &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}
				if body == "" {
					response.StatusCode = 404
				}
				return response, nil
			})
			p, err := fetchPublicChannel(ctx, tc.channel)
			if (err != nil) != tc.fail || p.Version != tc.want || !reflect.DeepEqual(visited, tc.urls) {
				t.Fatalf("got %q err=%v URLs=%v", p.Version, err, visited)
			}
		})
	}
}
