package identity

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"time"
)

const linuxTestIdentityOrigin = "https://sintet-identity.zzoyn522.workers.dev"
const linuxTestOfferPath = "/api/launcher/update?platform=linux&channel=test"
const linuxTestArtifactPath = "/api/launcher/update/linux/test/"

var linuxTestLabel = regexp.MustCompile(`^(?:0|[1-9][0-9]{0,8})\.(?:0|[1-9][0-9]{0,8})\.(?:0|[1-9][0-9]{0,8})-test[1-9][0-9]{0,8}$`)

// Restrict credentials to the fixed identity host, never the public feed or a
// redirected/externally supplied URL. The app caller never sees the bearer.
func (c *Client) linuxTestRequest(ctx context.Context, path string, timeout time.Duration) (*http.Response, error) {
	if c.ServiceBase != linuxTestIdentityOrigin {
		return nil, errors.New("invalid Linux TEST identity service")
	}
	c.mu.Lock()
	auth := c.credential
	generation := c.generation
	token := ""
	if auth != nil {
		token = auth.Token
	}
	c.mu.Unlock()
	if token == "" {
		return nil, errors.New("Linux TEST requires Sintet ID")
	}
	req, e := http.NewRequestWithContext(ctx, http.MethodGet, linuxTestIdentityOrigin+path, nil)
	if e != nil {
		return nil, e
	}
	req.Header.Set("Authorization", "Bearer "+token)
	client := *c.HTTP
	client.Timeout = timeout
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	res, e := client.Do(req)
	if e != nil {
		return nil, errors.New("Linux TEST identity service unavailable")
	}
	c.mu.Lock()
	same := c.generation == generation && c.credential != nil && c.credential.Token == token
	c.mu.Unlock()
	if !same {
		res.Body.Close()
		return nil, errors.New("Sintet ID session changed")
	}
	return res, nil
}

func (c *Client) LinuxTestUpdateOffer(ctx context.Context) (LauncherUpdateOffer, error) {
	var offer LauncherUpdateOffer
	res, e := c.linuxTestRequest(ctx, linuxTestOfferPath, 12*time.Second)
	if e != nil {
		return offer, e
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusUnauthorized || res.StatusCode == http.StatusForbidden {
		return offer, nil
	}
	if res.StatusCode != http.StatusOK && res.StatusCode != http.StatusNotFound {
		return offer, fmt.Errorf("Linux TEST offer: HTTP %d", res.StatusCode)
	}
	b, e := io.ReadAll(io.LimitReader(res.Body, (64<<10)+1))
	if e != nil || len(b) > 64<<10 {
		return offer, errors.New("invalid Linux TEST offer")
	}
	var wire struct {
		Tester  bool            `json:"tester"`
		Release json.RawMessage `json:"release"`
		Error   string          `json:"error"`
	}
	if e = json.Unmarshal(b, &wire); e != nil || !wire.Tester {
		return offer, errors.New("invalid Linux TEST entitlement response")
	}
	if res.StatusCode == http.StatusNotFound {
		if len(wire.Release) > 0 && string(wire.Release) != "null" {
			return offer, errors.New("unexpected Linux TEST release")
		}
		offer.Tester = true
		return offer, nil
	}
	if len(wire.Release) == 0 || string(wire.Release) == "null" {
		return offer, errors.New("missing Linux TEST signed release")
	}
	return LauncherUpdateOffer{Tester: true, Release: wire.Release}, nil
}

func (c *Client) LinuxTestUpdateArtifact(ctx context.Context, version string) (*http.Response, error) {
	if !linuxTestLabel.MatchString(version) {
		return nil, errors.New("invalid Linux TEST artifact label")
	}
	return c.linuxTestRequest(ctx, linuxTestArtifactPath+"Sintet-"+version+"-linux-x86_64.tar.gz", 0)
}
