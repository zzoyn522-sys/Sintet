package identity

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestServiceRetriesReadsAndPresenceButNotInvitations(t *testing.T) {
	for _, action := range []string{"read", "presence", "invite"} {
		t.Run(action, func(t *testing.T) {
			var calls atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if calls.Add(1) == 1 {
					w.WriteHeader(503)
					return
				}
				w.Write([]byte(`{"ok":true}`))
			}))
			defer server.Close()
			client := New(server.URL, filepath.Join(t.TempDir(), "credential"))
			method := http.MethodPost
			var body any = map[string]any{"action": action}
			if action == "read" {
				method, body = http.MethodGet, nil
			}
			var out map[string]bool
			err := client.request(context.Background(), method, "/api/social", "private-token", body, &out)
			if action == "invite" {
				if !TemporaryServiceError(err) || calls.Load() != 1 {
					t.Fatal("non-idempotent action retried", calls.Load(), err)
				}
			} else if err != nil || calls.Load() != 2 || !out["ok"] {
				t.Fatal("safe retry failed", calls.Load(), out, err)
			}
		})
	}
}

func TestServiceDoesNotRetryExpiredSession(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls.Add(1); w.WriteHeader(401) }))
	defer server.Close()
	err := New(server.URL, "").request(context.Background(), "GET", "/api/social", "private-token", nil, nil)
	if err == nil || TemporaryServiceError(err) || calls.Load() != 1 {
		t.Fatal("revoked session treated as a network interruption", err, calls.Load())
	}
}

func TestRetryAfterPausesOtherBackgroundRoutes(t *testing.T) {
	for _, status := range []int{http.StatusTooManyRequests, http.StatusServiceUnavailable} {
		var calls atomic.Int32
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			calls.Add(1)
			w.Header().Set("Retry-After", "45")
			w.WriteHeader(status)
		}))
		client := New(server.URL, "")
		first := client.request(t.Context(), http.MethodGet, "/api/social", "fixture", nil, nil)
		second := client.requestOnce(t.Context(), http.MethodPost, "/api/shared-builds", "fixture", nil, nil)
		server.Close()
		if !TemporaryServiceError(first) || !TemporaryServiceError(second) ||
			time.Until(ServiceRetryAt(first)) < 40*time.Second ||
			!ServiceRetryAt(first).Equal(ServiceRetryAt(second)) || calls.Load() != 1 {
			t.Fatalf("status %d ignored shared retry window: %v %v (%d requests)", status, first, second, calls.Load())
		}
	}
}

func TestServiceDiagnosticRemovesURLQueryAndToken(t *testing.T) {
	err := &serviceError{message: "unavailable", method: "GET", route: "/api/social/search?q=private", cause: &url.Error{Op: "Get", URL: "https://example.test/?token=private-token", Err: os.ErrDeadlineExceeded}, temporary: true}
	text := ServiceDiagnostic(err)
	if strings.Contains(text, "private") || !strings.Contains(text, "/api/social/search") || !strings.Contains(text, "timeout") {
		t.Fatal("unsafe or missing diagnostic detail", text)
	}
}

func TestRefreshProfileClearsRecoveredErrorWhenAccountUnchanged(t *testing.T) {
	account := Account{ID: "ba815a63-4176-45db-8e70-12e3801c1207", Username: "Fixture"}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{"account": account})
	}))
	defer server.Close()
	client := New(server.URL, "")
	client.credential = &credential{Account: account, Token: "private-token"}
	client.state.Error = "previous network failure"
	client.RefreshProfile(context.Background())
	if state := client.State(); state.Error != "" || state.Account == nil || *state.Account != account {
		t.Fatal("recovered profile still reports the previous error", state)
	}
}

func TestSocialServiceDiagnosticActionAndElapsed(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "45")
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()
	for _, tc := range []struct {
		action any
		want   string
	}{
		{"signal", "signal"}, {"relay-credentials", "relay-credentials"},
		{"private-unknown", "other"}, {[]string{"private-uncomparable"}, "other"},
	} {
		client := New(server.URL, "")
		err := client.request(t.Context(), http.MethodPost, "/api/social",
			"private-token", map[string]any{"action": tc.action, "description": "private-sdp", "peer": "private-peer"}, nil)
		if !TemporaryServiceError(err) || ServiceRetryAt(err).IsZero() {
			t.Fatal("retry semantics changed", err)
		}
		text := ServiceDiagnostic(err)
		if !strings.Contains(text, "action="+tc.want+" elapsed=") || !strings.Contains(text, "HTTP 503") || strings.Contains(text, "private") {
			t.Fatal("missing or unsafe diagnostic", text)
		}
	}
	if got := socialActionLabel(http.MethodGet, "/api/social", nil); got != "" {
		t.Fatal("GET action unexpectedly labeled", got)
	}
}
