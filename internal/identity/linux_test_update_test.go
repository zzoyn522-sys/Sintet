package identity

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

type linuxTestTransport func(*http.Request) (*http.Response, error)

func (f linuxTestTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestLinuxProtectedTestOffersAndArtifacts(t *testing.T) {
	token := strings.Repeat("x", 43)
	c := New("https://sintet.xyz", "")
	c.ServiceBase = linuxTestIdentityOrigin
	c.credential = &credential{Token: token}
	calls := 0
	status := 200
	body := `{"tester":true,"release":{"payload":"fixture","signature":"fixture"}}`
	c.HTTP.Transport = linuxTestTransport(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.Method != "GET" || r.URL.Scheme != "https" || r.URL.Host != "sintet-identity.zzoyn522.workers.dev" || r.Header.Get("Authorization") != "Bearer "+token {
			t.Fatal("unexpected request or credential destination")
		}
		if r.URL.String() != linuxTestIdentityOrigin+linuxTestOfferPath && r.URL.String() != linuxTestIdentityOrigin+linuxTestArtifactPath+"Sintet-1.1.28-test1-linux-x86_64.tar.gz" {
			t.Fatal("unexpected route")
		}
		return &http.Response{StatusCode: status, Header: http.Header{"Location": []string{"https://example.invalid/secret"}}, Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
	})
	got, e := c.LinuxTestUpdateOffer(t.Context())
	if e != nil || !got.Tester || len(got.Release) == 0 {
		t.Fatal(got, e)
	}
	status = 404
	body = `{"tester":true,"error":"No Linux TEST release published"}`
	got, e = c.LinuxTestUpdateOffer(t.Context())
	if e != nil || !got.Tester || len(got.Release) != 0 {
		t.Fatal(got, e)
	}
	status = 403
	got, e = c.LinuxTestUpdateOffer(t.Context())
	if e != nil || got.Tester {
		t.Fatal("revoked entitlement accepted")
	}
	status = 401
	got, e = c.LinuxTestUpdateOffer(t.Context())
	if e != nil || got.Tester {
		t.Fatal("expired session accepted")
	}
	status = 302
	before := calls
	res, e := c.LinuxTestUpdateArtifact(t.Context(), "1.1.28-test1")
	if e != nil {
		t.Fatal(e)
	}
	res.Body.Close()
	if res.StatusCode != 302 || calls != before+1 {
		t.Fatal("redirect followed")
	}
	before = calls
	for _, v := range []string{"1.1.28-alpha11", "1.1.28-test01", "1.1.28-test1?q=x", "../secret"} {
		if _, e := c.LinuxTestUpdateArtifact(t.Context(), v); e == nil {
			t.Fatal("invalid artifact label accepted")
		}
	}
	c.ServiceBase = "https://example.invalid"
	if _, e := c.LinuxTestUpdateOffer(t.Context()); e == nil || calls != before {
		t.Fatal("foreign credential destination accepted")
	}
}
func TestLinuxTestAccountGenerationChangeRejectsOffer(t *testing.T) {
	c := New("https://sintet.xyz", "")
	c.ServiceBase = linuxTestIdentityOrigin
	c.credential = &credential{Token: strings.Repeat("x", 43)}
	c.HTTP.Transport = linuxTestTransport(func(r *http.Request) (*http.Response, error) {
		c.mu.Lock()
		c.generation++
		c.mu.Unlock()
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"tester":true,"release":{"payload":"x"}}`)), Request: r}, nil
	})
	if got, e := c.LinuxTestUpdateOffer(t.Context()); e == nil || got.Tester {
		t.Fatal("stale account response accepted")
	}
}
