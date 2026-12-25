package identity

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestSavedSessionExpiryRecognition(t *testing.T) {
	account := Account{ID: "ba815a63-4176-45db-8e70-12e3801c1207", Username: "Fixture"}
	for _, fixture := range []struct {
		name string
		code int
		body string
		want bool
	}{
		{"worker", 401, `{"error":"Session expired"}`, true},
		{"site", 401, `{"error":"Сессия завершена."}`, true},
		{"proxy", 401, "Unauthorized", false},
		{"wrongCode", 403, `{"error":"Session expired"}`, false},
		{"serviceError", 503, `{"error":"Session expired"}`, false},
		{"accountDeletion", 410, `{"code":"ACCOUNT_DELETED","reason":"fixture"}`, false},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			var count atomic.Int32
			var recovered atomic.Bool
			local := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				count.Add(1)
				if r.URL.Path != "/api/launcher/session" || r.Method != "GET" || r.Header.Get("Authorization") != "Bearer "+strings.Repeat("a", 43) {
					t.Error("unexpected request")
				}
				if recovered.Load() {
					_ = json.NewEncoder(w).Encode(map[string]any{"account": account})
					return
				}
				w.WriteHeader(fixture.code)
				_, _ = w.Write([]byte(fixture.body))
			}))
			defer local.Close()
			for _, verify := range []bool{false, true} {
				c := New(local.URL, filepath.Join(t.TempDir(), "saved"))
				c.credential = &credential{Account: account, Token: strings.Repeat("a", 43), Expires: time.Now().Add(time.Hour)}
				recovered.Store(false)
				if verify {
					_, _ = c.Verify(t.Context())
				} else {
					_ = c.RefreshProfile(t.Context())
				}
				if c.State().SessionExpired != fixture.want || !c.HasSession() {
					t.Fatal("wrong state", c.State())
				}
				if fixture.want {
					recovered.Store(true)
					if err := c.RefreshProfile(t.Context()); err != nil || c.State().SessionExpired {
						t.Fatal("confirmed fresh session did not clear notice", err, c.State())
					}
				}
			}
			if count.Load() == 0 {
				t.Fatal("no validation")
			}
		})
	}
}

func TestNonSessionDenialAndClockDoNotConfirmExpiry(t *testing.T) {
	var requests atomic.Int32
	local := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		w.WriteHeader(401)
		_, _ = w.Write([]byte(`{"error":"Session expired"}`))
	}))
	defer local.Close()
	c := New(local.URL, "")
	c.credential = &credential{Account: Account{ID: "ba815a63-4176-45db-8e70-12e3801c1207", Username: "Fixture"}, Token: strings.Repeat("a", 43), Expires: time.Now().Add(-time.Hour)}
	if _, err := c.Verify(t.Context()); err == nil || c.State().SessionExpired || requests.Load() != 0 {
		t.Fatal("clock-only expiry confirmed a notice", err)
	}
	if _, err := c.UpdateOfferDetails(t.Context()); err == nil || errors.Is(err, errSessionExpired) || c.State().SessionExpired {
		t.Fatal("feature denial reported as session expiry", err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := c.RefreshProfile(ctx); !errors.Is(err, context.Canceled) || c.State().SessionExpired {
		t.Fatal("cancelled check changed session", err)
	}
}

func TestStaleExpiryResponseCannotFlagNewGeneration(t *testing.T) {
	reached, release := make(chan struct{}), make(chan struct{})
	local := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(reached)
		<-release
		w.WriteHeader(401)
		_, _ = w.Write([]byte(`{"error":"Session expired"}`))
	}))
	defer local.Close()
	c := New(local.URL, "")
	c.credential = &credential{Account: Account{ID: "ba815a63-4176-45db-8e70-12e3801c1207", Username: "Fixture"}, Token: strings.Repeat("a", 43), Expires: time.Now().Add(time.Hour)}
	done := make(chan error, 1)
	go func() { done <- c.RefreshProfile(t.Context()) }()
	<-reached
	c.mu.Lock()
	c.generation++
	c.credential = &credential{Account: c.credential.Account, Token: strings.Repeat("b", 43), Expires: time.Now().Add(time.Hour)}
	c.mu.Unlock()
	close(release)
	if err := <-done; !errors.Is(err, errSessionExpired) || c.State().SessionExpired {
		t.Fatal("old response flagged the newer login", err, c.State())
	}
}
