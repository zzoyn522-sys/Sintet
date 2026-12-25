package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestUpdateCinemaCampaignEligibility(t *testing.T) {
	const campaign = "2.0.1.52"
	for _, tt := range []struct {
		name, target, build, channel string
		preview, want                bool
	}{
		{"designated beta", campaign, campaign, "beta", false, true},
		{"opt-in absent", "", campaign, "beta", false, false},
		{"stable channel", campaign, campaign, "stable", false, false},
		{"standard stable build channel", campaign, campaign, "", false, false},
		{"TEST", campaign, campaign, "test", false, false},
		{"DEV", campaign, campaign, "dev", false, false},
		{"preview root", campaign, campaign, "beta", true, false},
		{"later beta", campaign, "2.0.1.54", "beta", false, false},
		{"later beta opted in by mistake", "2.0.1.54", "2.0.1.54", "beta", false, false},
		{"earlier beta", campaign, "2.0.1.50", "beta", false, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			c := newUpdateCinemaCampaign(t.TempDir(), tt.target, tt.build, tt.channel, tt.preview)
			if got := c.available(); got != tt.want {
				t.Fatalf("pending = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestUpdateCinemaCampaignFreshAndUpgradedFirstLaunch(t *testing.T) {
	for _, scenario := range []string{"fresh", "upgraded"} {
		t.Run(scenario, func(t *testing.T) {
			root := t.TempDir()
			if scenario == "upgraded" {
				if err := os.WriteFile(filepath.Join(root, "settings.json"), []byte("{}"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			start := func(build string) *App {
				return &App{updateCinema: newUpdateCinemaCampaign(root, launcherRevolutionBetaBuild, build, "beta", false)}
			}
			const selected = "2.0.1.52"
			if !start(selected).UpdateCinemaPending() {
				t.Fatal("first launch should offer the campaign")
			}
			resumed := start(selected)
			if !resumed.UpdateCinemaPending() || !resumed.AcknowledgeUpdateCinema() {
				t.Fatal("pre-presentation restart must leave the offer pending")
			}
			if resumed.UpdateCinemaPending() || resumed.AcknowledgeUpdateCinema() || start(selected).UpdateCinemaPending() {
				t.Fatal("seen campaign must remain consumed, even on same-build reinstall")
			}
			if start("2.0.1.54").UpdateCinemaPending() {
				t.Fatal("a subsequent release must not present the campaign")
			}
			if _, err := os.Stat(filepath.Join(root, "launcher-revolution.seen")); err != nil {
				t.Fatalf("durable marker missing: %v", err)
			}
		})
	}
}

func TestHolidayUpdateCinemaCampaignEligibility(t *testing.T) {
	const campaign = holidayUpdateStableBuild
	for _, tt := range []struct {
		name, target, build, channel string
		preview, want                bool
	}{
		{"official stable default channel", campaign, campaign, "", false, true},
		{"explicit stable channel", campaign, campaign, "stable", false, true},
		{"opt-in absent", "", campaign, "", false, false},
		{"beta", campaign, campaign, "beta", false, false},
		{"test", campaign, campaign, "test", false, false},
		{"dev", campaign, campaign, "dev", false, false},
		{"preview root", campaign, campaign, "", true, false},
		{"earlier stable", campaign, "2.0.1.55", "", false, false},
		{"later stable", campaign, "2.0.1.59", "", false, false},
		{"later stable opted in by mistake", "2.0.1.59", "2.0.1.59", "", false, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			c := newHolidayUpdateCinemaCampaign(t.TempDir(), tt.target, tt.build, tt.channel, tt.preview)
			if got := c.available(); got != tt.want {
				t.Fatalf("pending = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestHolidayUpdateCinemaVariantBoundaries(t *testing.T) {
	c := newHolidayUpdateCinemaCampaign(t.TempDir(), holidayUpdateStableBuild, holidayUpdateStableBuild, "", false)
	for _, zone := range []*time.Location{time.FixedZone("east", 14*60*60), time.FixedZone("west", -12*60*60)} {
		start := time.Date(2026, time.December, 25, 0, 0, 0, 0, zone)
		end := time.Date(2027, time.January, 8, 0, 0, 0, 0, zone)
		for _, tt := range []struct {
			name string
			now  time.Time
			want string
		}{
			{"before window", start.Add(-time.Nanosecond), "standard"},
			{"start midnight", start, "holiday"},
			{"new year", time.Date(2027, time.January, 1, 0, 0, 0, 0, zone), "holiday"},
			{"last nanosecond", end.Add(-time.Nanosecond), "holiday"},
			{"end midnight", end, "standard"},
			{"not recurring next year", start.AddDate(1, 0, 0), "standard"},
		} {
			t.Run(zone.String()+"/"+tt.name, func(t *testing.T) {
				if got := c.variant(tt.now); got != tt.want {
					t.Fatalf("variant = %q, want %q", got, tt.want)
				}
			})
		}
	}
}

func TestHolidayUpdateCinemaOnceAcrossVariantsAndLegacy(t *testing.T) {
	holiday := time.Date(2026, time.December, 25, 12, 0, 0, 0, time.Local)
	standard := time.Date(2027, time.January, 8, 12, 0, 0, 0, time.Local)
	for _, upgraded := range []bool{false, true} {
		for _, shownAt := range []time.Time{holiday, standard} {
			root := t.TempDir()
			if upgraded {
				// Previous beta acknowledgment cannot consume the new stable update.
				legacy := &App{updateCinema: selectUpdateCinemaCampaign(root, launcherRevolutionBetaBuild, holidayUpdateStableBuild, launcherRevolutionBetaBuild, "beta", false)}
				if got := legacy.UpdateCinemaVariant(); got != "legacy" || !legacy.AcknowledgeUpdateCinema() {
					t.Fatalf("legacy campaign changed: %q", got)
				}
			}
			start := func() *App {
				return &App{updateCinema: selectUpdateCinemaCampaign(root, launcherRevolutionBetaBuild, holidayUpdateStableBuild, holidayUpdateStableBuild, "", false)}
			}
			first := start()
			if !first.UpdateCinemaPending() {
				t.Fatal("new holiday campaign must be pending")
			}
			// Opening the application or querying the variant alone must not consume it.
			want := "holiday"
			if shownAt.Equal(standard) {
				want = "standard"
			}
			if got := first.updateCinema.variant(shownAt); got != want {
				t.Fatalf("variant = %q, want %q", got, want)
			}
			resumed := start()
			if !resumed.UpdateCinemaPending() || !resumed.AcknowledgeUpdateCinema() {
				t.Fatal("presentation must consume the pending campaign")
			}
			if resumed.AcknowledgeUpdateCinema() || first.UpdateCinemaPending() || start().UpdateCinemaPending() {
				t.Fatal("acknowledged release cannot replay")
			}
			for _, now := range []time.Time{holiday, standard, standard.AddDate(1, 0, 0)} {
				if got := start().updateCinema.variant(now); got != "" {
					t.Fatalf("consumed campaign returned variant %q after date change", got)
				}
			}
			if _, err := os.Stat(filepath.Join(root, holidayUpdateMarker)); err != nil {
				t.Fatalf("durable stable marker missing: %v", err)
			}
			if upgraded {
				if _, err := os.Stat(filepath.Join(root, "launcher-revolution.seen")); err != nil {
					t.Fatalf("legacy marker missing: %v", err)
				}
			}
		}
	}
}
