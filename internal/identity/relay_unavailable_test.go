package identity

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRelayCredentialsUnavailableClassification(t *testing.T) {
	for _, tc := range []struct {
		name, action, retry string
		status              int
		want                bool
	}{
		{"503", "relay-credentials", "", 503, true},
		{"cooldown", "relay-credentials", "45", 503, false},
		{"auth", "relay-credentials", "", 401, false},
		{"limit", "relay-credentials", "", 429, false},
		{"other action", "room-join", "", 503, false},
		{"500", "relay-credentials", "", 500, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if tc.retry != "" {
					w.Header().Set("Retry-After", tc.retry)
				}
				w.WriteHeader(tc.status)
			}))
			defer srv.Close()
			err := New(srv.URL, "").request(context.Background(), "POST", "/api/social", "fixture", map[string]any{"action": tc.action}, nil)
			if got := RelayCredentialsUnavailable(fmt.Errorf("wrapped: %w", err)); got != tc.want {
				t.Fatal(got, tc.want, err)
			}
		})
	}
	if RelayCredentialsUnavailable(context.Canceled) {
		t.Fatal("cancellation accepted")
	}
}
