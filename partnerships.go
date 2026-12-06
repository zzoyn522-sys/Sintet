package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const partnershipFeedPath = "/api/launcher/partnerships"

type partnerLink struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}

type launcherPartner struct {
	Name        string        `json:"name"`
	Subtitle    string        `json:"subtitle"`
	Description string        `json:"description"`
	Links       []partnerLink `json:"links"`
	AvatarURL   string        `json:"avatarUrl"`
}

func (a *App) LauncherPartnerships() ([]launcherPartner, error) {
	base, err := url.Parse(a.profiles.base)
	if err != nil || (base.Scheme != "https" && base.Scheme != "http") || base.Host == "" {
		return nil, errors.New("invalid partnerships service")
	}
	ctx, cancel := context.WithTimeout(a.ctx, 6*time.Second)
	defer cancel()
	endpoint := strings.TrimRight(a.profiles.base, "/") + partnershipFeedPath
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return []launcherPartner{}, nil
	}
	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("partnerships service unavailable")
	}
	const limit = 2 << 20
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil || len(body) > limit {
		return nil, errors.New("could not read partnerships")
	}
	var feed struct {
		Partners []launcherPartner `json:"partners"`
	}
	if err := json.Unmarshal(body, &feed); err != nil {
		return nil, err
	}
	for i := range feed.Partners {
		avatar, err := url.Parse(feed.Partners[i].AvatarURL)
		feed.Partners[i].AvatarURL = ""
		if err == nil && avatar.Host == "" && !avatar.IsAbs() && avatar.Path == partnershipFeedPath+"/avatar" {
			feed.Partners[i].AvatarURL = base.ResolveReference(avatar).String()
		}
	}
	return feed.Partners, nil
}
