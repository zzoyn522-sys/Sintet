package packsync

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

type manifestDiagnosticFetcher struct {
	body   string
	status int
}

func (f manifestDiagnosticFetcher) PackGet(context.Context, string) (*http.Response, error) {
	return &http.Response{StatusCode: f.status, Body: io.NopCloser(strings.NewReader(f.body))}, nil
}

func TestManifestHTTPDiagnosticAllowlist(t *testing.T) {
	for _, tc := range []struct {
		name, body, want string
		status           int
	}{
		{"empty host", "Host pack not prepared\n", "Host pack not prepared", 503},
		{"missing handler", "Pack sharing unavailable\n", "Pack sharing unavailable", 503},
		{"untrusted input", "private token\n", "", 503},
		{"extra text", "Host pack not prepared\nprivate token", "", 503},
		{"oversized", "Host pack not prepared" + strings.Repeat(" ", 200), "", 503},
		{"other status", "Host pack not prepared\n", "", 403},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ReadManifest(context.Background(), manifestDiagnosticFetcher{tc.body, tc.status})
			var status ManifestHTTPError
			if !errors.As(err, &status) || int(status) != tc.status {
				t.Fatalf("lost HTTP status: %v", err)
			}
			want := status.Error()
			if tc.want != "" {
				want += " (" + tc.want + ")"
			}
			if err.Error() != want {
				t.Fatalf("unexpected diagnostic: %v", err)
			}
		})
	}
}
