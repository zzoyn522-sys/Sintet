package main

import (
	"os"
	"path/filepath"
	"time"
)

const launcherRevolutionBetaBuild = "2.0.1.52" // 1.1.26 BETA internal build.

// Set only by the designated official release build. Preview and subsequent
// BETA/official releases cannot enable this campaign for a different version.
var launcherRevolutionBuild string

const holidayUpdateStableBuild = "2.0.1.57" // 1.1.28 STABLE internal build.

// Deliberate release opt-in, independent of the previous BETA campaign.
var holidayUpdateBuild string

const holidayUpdateMarker = "stable-1.1.28-winter-2026.seen"

type updateCinemaCampaign struct {
	seen     string
	seasonal bool
}

func newUpdateCinemaCampaign(root, target, build, channel string, preview bool) *updateCinemaCampaign {
	if target != launcherRevolutionBetaBuild || build != target || channel != "beta" || preview {
		return nil
	}
	// Initial launch of the exact BETA qualifies even if no settings or
	// updater handoff exist yet. Upgrades and clean installs share this path.
	return &updateCinemaCampaign{seen: filepath.Join(root, "launcher-revolution.seen")}
}

func newHolidayUpdateCinemaCampaign(root, target, build, channel string, preview bool) *updateCinemaCampaign {
	if target != holidayUpdateStableBuild || build != target || (channel != "" && channel != "stable") || preview {
		return nil
	}
	// Both variants consume the same release-specific marker. The variant is
	// not baked into the installer or remembered from an earlier launch.
	return &updateCinemaCampaign{seen: filepath.Join(root, holidayUpdateMarker), seasonal: true}
}

func selectUpdateCinemaCampaign(root, revolutionTarget, holidayTarget, build, channel string, preview bool) *updateCinemaCampaign {
	if c := newHolidayUpdateCinemaCampaign(root, holidayTarget, build, channel, preview); c != nil {
		return c
	}
	return newUpdateCinemaCampaign(root, revolutionTarget, build, channel, preview)
}

func (c *updateCinemaCampaign) variant(now time.Time) string {
	if !c.available() {
		return ""
	}
	if !c.seasonal {
		return "legacy"
	}
	// Use the date in the local timezone, including all of Jan 7.
	start := time.Date(2026, time.December, 25, 0, 0, 0, 0, now.Location())
	end := time.Date(2027, time.January, 8, 0, 0, 0, 0, now.Location())
	if !now.Before(start) && now.Before(end) {
		return "holiday"
	}
	return "standard"
}

func (c *updateCinemaCampaign) available() bool {
	if c == nil {
		return false
	}
	_, err := os.Lstat(c.seen)
	return os.IsNotExist(err)
}

func (a *App) UpdateCinemaPending() bool {
	return a.updateCinema.available()
}

// UpdateCinemaVariant is queried when the modal can actually be presented,
// so a deferred first launch uses the current local date.
func (a *App) UpdateCinemaVariant() string {
	return a.updateCinema.variant(time.Now())
}

func (a *App) AcknowledgeUpdateCinema() bool {
	c := a.updateCinema
	if !c.available() {
		return false
	}
	f, err := os.OpenFile(c.seen, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return false
	}
	_ = f.Close()
	return true
}
