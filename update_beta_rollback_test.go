package main

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBetaRollbackAccessAndRevocation(t *testing.T) {
	pub, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	oldKey := updatePublicKeyHex
	updatePublicKeyHex = hex.EncodeToString(pub)
	t.Cleanup(func() { updatePublicKeyHex = oldKey })
	manifest := func(p updatePayload, bad bool) string {
		raw, e := json.Marshal(p)
		if e != nil {
			t.Fatal(e)
		}
		sig := ed25519.Sign(private, raw)
		if bad {
			sig[0] ^= 1
		}
		out, e := json.Marshal(signedUpdateEnvelope{Payload: base64.StdEncoding.EncodeToString(raw), Signature: base64.StdEncoding.EncodeToString(sig)})
		if e != nil {
			t.Fatal(e)
		}
		return string(out)
	}
	auth := updatePayload{Version: "2.0.1.52", DisplayVersion: "1.1.26", Beta: true, URL: "https://sintet-updates.zzoyn522.workers.dev/stable/Sintet-2.0.1.52.exe", SHA256: strings.Repeat("a", 64), Size: 240}
	for _, tc := range []struct {
		name, current, running, selected string
		archiveStatus, pinStatus         int
		change                           func(*updatePayload)
		badSig, diverge, ok              bool
	}{
		{"authorized", "2.0.1.54", "beta", "beta", 200, 200, nil, false, false, true},
		{"archive revoked", "2.0.1.54", "beta", "beta", 404, 200, nil, false, false, false},
		{"pin revoked", "2.0.1.54", "beta", "beta", 200, 404, nil, false, false, false},
		{"bad signature", "2.0.1.54", "beta", "beta", 200, 200, nil, true, false, false},
		{"different pin", "2.0.1.54", "beta", "beta", 200, 200, nil, false, true, false},
		{"arbitrary URL", "2.0.1.54", "beta", "beta", 200, 200, func(p *updatePayload) { p.URL = "https://other.example/bad.exe" }, false, false, false},
		{"stable offer", "2.0.1.54", "beta", "beta", 200, 200, func(p *updatePayload) {
			p.Beta = false
			p.Version = "2.0.1.51"
			p.URL = "https://sintet-updates.zzoyn522.workers.dev/stable/Sintet-2.0.1.51.exe"
		}, false, false, false},
		{"test selection", "2.0.1.54", "beta", "test", 200, 200, nil, false, false, false},
		{"stable selection", "2.0.1.54", "beta", "stable", 200, 200, nil, false, false, false},
		{"stable binary", "2.0.1.54", "stable", "beta", 200, 200, nil, false, false, false},
		{"same running version", "2.0.1.52", "beta", "beta", 200, 200, nil, false, false, false},
		{"invalid signed size", "2.0.1.54", "beta", "beta", 200, 200, func(p *updatePayload) { p.Size = 0 }, false, false, false},
		{"invalid signed hash", "2.0.1.54", "beta", "beta", 200, 200, func(p *updatePayload) { p.SHA256 = "invalid" }, false, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			old := http.DefaultTransport
			t.Cleanup(func() { http.DefaultTransport = old })
			p := auth
			if tc.change != nil {
				tc.change(&p)
			}
			http.DefaultTransport = channelRoundTrip(func(req *http.Request) (*http.Response, error) {
				if req.Header.Get("Cache-Control") != "no-cache, no-store" {
					t.Fatal("unchecked cached archive")
				}
				status := tc.archiveStatus
				out := manifest(p, tc.badSig)
				switch req.URL.String() {
				case betaRollbackManifestURL:
				case betaManifestURL:
					if req.Header.Get("User-Agent") != "Sintet-Updater/"+p.Version {
						t.Fatal("wrong native probe")
					}
					status = tc.pinStatus
					q := p
					if tc.diverge {
						q.SHA256 = strings.Repeat("b", 64)
					}
					out = manifest(q, false)
				default:
					t.Fatalf("unexpected URL %s", req.URL)
				}
				return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(out)), Header: make(http.Header)}, nil
			})
			_, err := authorizedBetaRollback(context.Background(), tc.current, tc.running, tc.selected)
			if (err == nil) != tc.ok {
				t.Fatalf("available=%v err=%v", err == nil, err)
			}
		})
	}
}

func TestBetaRollbackQueueCancelAndRevocation(t *testing.T) {
	pub, k, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	oldKey, oldVersion, oldChannel, oldTransport := updatePublicKeyHex, launcherVersion, launcherChannel, http.DefaultTransport
	t.Cleanup(func() {
		updatePublicKeyHex, launcherVersion, launcherChannel, http.DefaultTransport = oldKey, oldVersion, oldChannel, oldTransport
	})
	updatePublicKeyHex, launcherVersion, launcherChannel = hex.EncodeToString(pub), "2.0.1.54", "beta"
	p := updatePayload{Version: "2.0.1.52", DisplayVersion: "1.1.26", Beta: true, URL: "https://sintet-updates.zzoyn522.workers.dev/stable/Sintet-2.0.1.52.exe", SHA256: strings.Repeat("a", 64), Size: 240}
	raw, _ := json.Marshal(p)
	env, _ := json.Marshal(signedUpdateEnvelope{Payload: base64.StdEncoding.EncodeToString(raw), Signature: base64.StdEncoding.EncodeToString(ed25519.Sign(k, raw))})
	revoked := false
	calls := 0
	http.DefaultTransport = channelRoundTrip(func(r *http.Request) (*http.Response, error) {
		if r.URL.String() != betaRollbackManifestURL && r.URL.String() != betaManifestURL {
			t.Fatalf("unexpected download %s", r.URL)
		}
		calls++
		status := 200
		if revoked {
			status = 404
		}
		return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(string(env))), Header: make(http.Header)}, nil
	})
	profile := t.TempDir()
	file := filepath.Join(profile, "settings.json")
	if err = os.WriteFile(file, []byte("owner settings fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	app := &App{profiles: &profileRoster{root: profile}, updates: newUpdateManager(filepath.Join(profile, "Updates"))}
	offer, err := app.BetaRollbackOffer()
	if err != nil || offer.Label != "1.1.26 BETA" {
		t.Fatal(offer, err)
	}
	if app.UpdateState().Available {
		t.Fatal("preview started update")
	}
	if err = app.QueueBetaRollback(offer.Version, "different"); err == nil {
		t.Fatal("wrong confirmation accepted")
	}
	if err = app.QueueBetaRollback(offer.Version, offer.SHA256); err != nil {
		t.Fatal(err)
	}
	if v := app.UpdateState(); !v.Available || !v.Rollback || v.Downloading {
		t.Fatal(v)
	}
	if err = app.QueueBetaRollback(offer.Version, offer.SHA256); err == nil {
		t.Fatal("duplicate queued")
	}
	app.CancelBetaRollback()
	if v := app.UpdateState(); v.Available || v.Rollback {
		t.Fatal(v)
	}
	if err = app.QueueBetaRollback(offer.Version, offer.SHA256); err != nil {
		t.Fatal(err)
	}
	revoked = true
	if err = app.InstallUpdate(); err == nil {
		t.Fatal("revoked release downloaded")
	}
	if v := app.UpdateState(); v.Available || v.Rollback || v.Downloading {
		t.Fatal(v)
	}
	if selectedUpdateChannel(profile, "") != "beta" {
		t.Fatal("rollback altered update prefs")
	}
	got, _ := os.ReadFile(file)
	if string(got) != "owner settings fixture" {
		t.Fatal(fmt.Sprintf("owner data changed: %s", got))
	}
	if calls < 10 {
		t.Fatal("Archive and pin not revalidated")
	}
}
