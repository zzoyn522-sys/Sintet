package identity

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func TestPixFreeReservationAuthenticatesOnlyConfirmedAccounts(t *testing.T) {
	calls := 0
	c := newPixTextFixture(func(req *http.Request) (*http.Response, error) {
		calls++
		if req.Method != "POST" || req.URL.String() != "https://identity.example"+pixFreeReservationPath {
			t.Fatalf("unexpected route %s %s", req.Method, req.URL)
		}
		if req.Header.Get("Authorization") != "Bearer "+strings.Repeat("x", 43) {
			t.Fatal("missing bearer")
		}
		var payload map[string]any
		if err := json.NewDecoder(req.Body).Decode(&payload); err != nil || len(payload) != 2 || payload["ageConfirmed"] != true || payload["termsAccepted"] != true {
			t.Fatalf("bad payload: %v %v", payload, err)
		}
		return pixFixtureResponse(200, `{"reserved":true,"startsAt":null,"endsAt":null,"accessGranted":false}`, nil)
	})
	c.base = "https://site.example"
	c.ServiceBase = "https://identity.example"
	for _, tc := range []struct {
		id         string
		age, terms bool
	}{{"", true, true}, {"different-account", true, true}, {"fixture-id", false, true}, {"fixture-id", true, false}} {
		if _, err := c.ClaimPixFree(context.Background(), tc.id, tc.age, tc.terms); err == nil {
			t.Fatal("invalid confirmation accepted")
		}
	}
	if calls != 0 {
		t.Fatal("sent invalid request")
	}
	got, err := c.ClaimPixFree(context.Background(), "fixture-id", true, true)
	if err != nil || !got.Reserved || got.AccessGranted || got.StartsAt != nil || got.EndsAt != nil || calls != 1 {
		t.Fatalf("unexpected reservation %+v %v calls %d", got, err, calls)
	}
}

func TestPixFreeRejectsMissingOrActiveReservation(t *testing.T) {
	for _, tc := range []struct {
		code int
		body string
	}{{200, `{"reserved":true}`}, {200, `{"reserved":true,"accessGranted":true}`}, {200, `{"reserved":false,"accessGranted":false}`}, {200, `{"reserved":true,"startsAt":"2027-01-01T00:00:00Z","accessGranted":false}`}, {404, `{}`}, {401, `{}`}} {
		c := newPixTextFixture(func(*http.Request) (*http.Response, error) { return pixFixtureResponse(tc.code, tc.body, nil) })
		c.base = "https://identity.example"
		if got, err := c.ClaimPixFree(context.Background(), "fixture-id", true, true); err == nil || got.Reserved {
			t.Fatalf("accepted invalid response %+v, %v", got, err)
		}
	}
}

func TestPixFreeDiscardsStaleAccountResponse(t *testing.T) {
	var c *Client
	c = newPixTextFixture(func(*http.Request) (*http.Response, error) {
		c.mu.Lock()
		c.generation++
		c.mu.Unlock()
		return pixFixtureResponse(200, `{"reserved":true,"startsAt":null,"endsAt":null,"accessGranted":false}`, nil)
	})
	c.base = "https://identity.example"
	if got, err := c.ClaimPixFree(context.Background(), "fixture-id", true, true); err != PixChatSession || got.Reserved {
		t.Fatalf("accepted stale response %+v, %v", got, err)
	}
}
func TestPixFreeStatusReadsOnlyCurrentAccount(t *testing.T) {
	const pending = `{"reserved":true,"startsAt":null,"endsAt":null,"accessGranted":false}`
	const empty = `{"reserved":false,"startsAt":null,"endsAt":null,"accessGranted":false}`
	const started = `{"reserved":true,"startsAt":"2027-01-01T00:00:00Z","endsAt":"2028-01-01T00:00:00Z","accessGranted":false}`
	calls := 0
	c := newPixTextFixture(func(req *http.Request) (*http.Response, error) {
		if req.Method != http.MethodGet || req.URL.String() != "https://identity.example"+pixFreeReservationPath {
			t.Fatalf("unexpected route %s %s", req.Method, req.URL)
		}
		if req.Header.Get("Authorization") != "Bearer "+strings.Repeat("x", 43) || req.Body != nil || req.ContentLength != 0 {
			t.Fatal("status request must use only the existing bearer, without a claim payload")
		}
		body := []string{empty, pending, started}[calls]
		calls++
		return pixFixtureResponse(200, body, nil)
	})
	c.base = "https://site.example"
	c.ServiceBase = "https://identity.example"
	for _, id := range []string{"", "different-account"} {
		if _, err := c.PixFreeStatus(context.Background(), id); err != PixChatSession {
			t.Fatalf("invalid account allowed: %v", err)
		}
	}
	if calls != 0 {
		t.Fatal("invalid account sent a request")
	}
	got, err := c.PixFreeStatus(context.Background(), "fixture-id")
	if err != nil || got.Reserved || got.AccessGranted || got.StartsAt != nil || got.EndsAt != nil {
		t.Fatalf("unreserved status invalid: %+v %v", got, err)
	}
	got, err = c.PixFreeStatus(context.Background(), "fixture-id")
	if err != nil || !got.Reserved || got.AccessGranted || got.StartsAt != nil || got.EndsAt != nil {
		t.Fatalf("pending status invalid: %+v %v", got, err)
	}
	got, err = c.PixFreeStatus(context.Background(), "fixture-id")
	if err != nil || !got.Reserved || got.AccessGranted || got.StartsAt == nil || got.EndsAt == nil ||
		got.StartsAt.Year() != 2027 || got.EndsAt.Year() != 2028 || calls != 3 {
		t.Fatalf("started status invalid: %+v %v", got, err)
	}
}

func TestPixFreeStatusRejectsInvalidResponses(t *testing.T) {
	for _, tc := range []struct {
		code int
		body string
	}{
		{200, `{"accessGranted":false}`},
		{200, `{"reserved":null,"accessGranted":false}`},
		{200, `{"reserved":false}`},
		{200, `{"reserved":false,"accessGranted":true}`},
		{200, `{"reserved":true,"startsAt":"2027-01-01T00:00:00Z","accessGranted":false}`},
		{200, `{"reserved":false,"startsAt":"2027-01-01T00:00:00Z","endsAt":"2028-01-01T00:00:00Z","accessGranted":false}`},
		{200, `{"reserved":true,"startsAt":"2028-01-01T00:00:00Z","endsAt":"2027-01-01T00:00:00Z","accessGranted":false}`},
		{200, `{"reserved":true,"startsAt":"2027-01-01T00:00:00Z","endsAt":"2027-01-01T00:00:00Z","accessGranted":false}`},
		{200, `{"reserved":true,"startsAt":"not-a-date","endsAt":"2028-01-01T00:00:00Z","accessGranted":false}`},
		{401, `{}`},
		{503, `{}`},
	} {
		c := newPixTextFixture(func(*http.Request) (*http.Response, error) {
			return pixFixtureResponse(tc.code, tc.body, nil)
		})
		c.base = "https://identity.example"
		if got, err := c.PixFreeStatus(context.Background(), "fixture-id"); err == nil || got.Reserved {
			t.Fatalf("accepted invalid response %s: %+v %v", tc.body, got, err)
		}
	}
}

func TestPixFreeStatusDiscardsChangedSession(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*Client)
	}{
		{"generation", func(c *Client) { c.generation++ }},
		{"token", func(c *Client) { c.credential.Token = "changed" }},
		{"account", func(c *Client) { c.credential.Account.ID = "changed" }},
		{"logout", func(c *Client) { c.credential = nil }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var c *Client
			c = newPixTextFixture(func(*http.Request) (*http.Response, error) {
				c.mu.Lock()
				tc.change(c)
				c.mu.Unlock()
				return pixFixtureResponse(200, `{"reserved":true,"startsAt":null,"endsAt":null,"accessGranted":false}`, nil)
			})
			c.base = "https://identity.example"
			if got, err := c.PixFreeStatus(context.Background(), "fixture-id"); err != PixChatSession || got.Reserved {
				t.Fatalf("accepted stale status: %+v %v", got, err)
			}
		})
	}
}
