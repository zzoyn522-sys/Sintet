package identity

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type pixTextTransport func(*http.Request) (*http.Response, error)

func (fn pixTextTransport) RoundTrip(req *http.Request) (*http.Response, error) { return fn(req) }

func newPixTextFixture(fn pixTextTransport) *Client {
	return &Client{credential: &credential{Account: Account{ID: "fixture-id"}, Token: strings.Repeat("x", 43)}, HTTP: &http.Client{Transport: fn}}
}
func pixFixtureResponse(status int, body string, headers http.Header) (*http.Response, error) {
	return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body)), Header: headers}, nil
}

func TestPixTesterChatUsesOnlyTextEndpoint(t *testing.T) {
	c := newPixTextFixture(func(req *http.Request) (*http.Response, error) {
		if req.Method != "POST" || req.URL.String() != pixTesterChatURL {
			t.Fatalf("unexpected request %s %s", req.Method, req.URL)
		}
		if req.Header.Get("Authorization") != "Bearer "+strings.Repeat("x", 43) {
			t.Fatal("missing synthetic session")
		}
		var input map[string]any
		if err := json.NewDecoder(req.Body).Decode(&input); err != nil || len(input) != 1 || input["message"] != "hello" {
			t.Fatalf("unexpected payload: %#v, %v", input, err)
		}
		return pixFixtureResponse(200, `{"reply":" <b>Hello</b> ","call":{"name":"not-executable"}}`, nil)
	})
	got, err := c.PixChat(context.Background(), "fixture-id", " hello ")
	if got != "<b>Hello</b>" || err != nil {
		t.Fatalf("unexpected result %q, %v", got, err)
	}
}

func TestPixTesterChatRejectsFailuresWithoutLegacyFallback(t *testing.T) {
	for _, tt := range []struct {
		name   string
		code   int
		want   PixChatError
		body   string
		header http.Header
	}{
		{"no-role", 403, PixChatTesterDenied, `{"reply":"must ignore"}`, nil},
		{"no-session", 401, PixChatSession, "", nil},
		{"rate-limited", 429, PixChatRateLimited, "", nil},
		{"gone-session", 410, PixChatSession, "", nil},
		{"server-timeout", 504, PixChatTimedOut, "", nil},
		{"no-worker", 404, PixChatUnavailable, "", nil},
		{"redirect", 307, PixChatUnavailable, "", http.Header{"Location": []string{"/agent-v6"}}},
		{"structured-only", 200, PixChatUnavailable, `{"call":{"name":"ignored"}}`, nil},
		{"oversized", 200, PixChatUnavailable, `{"reply":"` + strings.Repeat("x", 8192) + `"}`, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			c := newPixTextFixture(func(req *http.Request) (*http.Response, error) {
				calls++
				if req.URL.String() != pixTesterChatURL {
					t.Fatal("fallback/redirected request")
				}
				return pixFixtureResponse(tt.code, tt.body, tt.header)
			})
			if got, err := c.PixChat(context.Background(), "fixture-id", "hello"); got != "" || err != tt.want || calls != 1 {
				t.Fatalf("invalid response result %q, %v, requests %d", got, err, calls)
			}
		})
	}
}
func TestPixTesterChatAccountScope(t *testing.T) {
	var c *Client
	c = newPixTextFixture(func(req *http.Request) (*http.Response, error) {
		c.mu.Lock()
		c.generation++
		c.mu.Unlock()
		return pixFixtureResponse(200, `{"reply":"stale"}`, nil)
	})
	if got, err := c.PixChat(context.Background(), "no-access", "hello"); got != "" || err == nil || c.generation != 0 {
		t.Fatal("sent with wrong local account")
	}
	if got, err := c.PixChat(context.Background(), "fixture-id", "hello"); got != "" || err == nil || c.generation != 1 {
		t.Fatal("accepted obsolete session response")
	}
}

// Evaluate a synthetic slow response against the transport deadline without waiting wall-clock seconds.
func TestPixTesterChatAllowsDelayedWorkerReply(t *testing.T) {
	c := newPixTextFixture(func(req *http.Request) (*http.Response, error) {
		deadline, ok := req.Context().Deadline()
		longIdentityAndModel := time.Now().Add(24 * time.Second)
		if !ok || !deadline.After(longIdentityAndModel) {
			return nil, context.DeadlineExceeded
		}
		return pixFixtureResponse(200, "{\"reply\":\"slow answer\"}", nil)
	})
	c.HTTP.Timeout = 15 * time.Second
	ctx, cancel := context.WithTimeout(context.Background(), PixChatTimeout)
	defer cancel()
	reply, err := c.PixChat(ctx, "fixture-id", "hi")
	if err != nil || reply != "slow answer" {
		t.Fatalf("slow model lost: %q, %v", reply, err)
	}
	if c.HTTP.Timeout != 15*time.Second {
		t.Fatal("changed shared timeout")
	}
}
func TestPixTesterChatTimeoutReportsSafeCodeWithoutRetry(t *testing.T) {
	calls := 0
	c := newPixTextFixture(func(req *http.Request) (*http.Response, error) {
		calls++
		return nil, context.DeadlineExceeded
	})
	if reply, err := c.PixChat(context.Background(), "fixture-id", "hi"); reply != "" || err != PixChatTimedOut || calls != 1 {
		t.Fatalf("unexpected result %q, %v, %d requests", reply, err, calls)
	}
}

// Stage hints are only accepted from short JSON 5xx responses and never grant access.
func TestPixTesterChatAllowlistedWorkerStages(t *testing.T) {
	for _, tt := range []struct {
		name, contentType, body string
		status                  int
		want                    PixChatError
	}{
		{"rate-stage", "application/json", `{"stage":"rate_limit"}`, 503, PixChatRateCheck},
		{"session-stage", "application/json", `{"stage":"identity_session"}`, 503, PixChatSessionCheck},
		{"entitlement-stage", "application/json", `{"stage":"identity_entitlement"}`, 504, PixChatEntitlementCheck},
		{"model-stage", "application/json; charset=utf-8", `{"stage":"model_backend","error":"synthetic-private-code"}`, 503, PixChatModelBackend},
		{"timeout-stage", "application/json", `{"stage":"model_timeout"}`, 504, PixChatTimedOut},
		{"output-stage", "application/json", `{"stage":"model_output"}`, 503, PixChatModelOutput},
		{"session-priority", "application/json", `{"stage":"model_output","reply":"ignored"}`, 401, PixChatSession},
		{"tester-priority", "application/json", `{"stage":"model_output","reply":"ignored"}`, 403, PixChatTesterDenied},
		{"rate-priority", "application/json", `{"stage":"identity_entitlement"}`, 429, PixChatRateLimited},
		{"wrong-mime", "text/plain", `{"stage":"model_output"}`, 503, PixChatUnavailable},
		{"irrelevant-status", "application/json", `{"stage":"model_output"}`, 501, PixChatUnavailable},
		{"unknown-stage", "application/json", `{"stage":"synthetic-private-code"}`, 503, PixChatUnavailable},
		{"malformed", "application/json", `{"stage":"model_output"} null`, 503, PixChatUnavailable},
		{"oversized", "application/json", `{"stage":"model_output"}` + strings.Repeat(" ", 1024), 503, PixChatUnavailable},
	} {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			c := newPixTextFixture(func(req *http.Request) (*http.Response, error) {
				calls++
				return pixFixtureResponse(tt.status, tt.body, http.Header{"Content-Type": []string{tt.contentType}})
			})
			text, err := c.PixChat(context.Background(), "fixture-id", "hi")
			if text != "" || err != tt.want || calls != 1 {
				t.Fatalf("unexpected status handling: %q, %v, %d request(s)", text, err, calls)
			}
		})
	}
}
