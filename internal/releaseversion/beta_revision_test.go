package releaseversion

import "testing"

func TestBetaRevisionCompatibility(t *testing.T) {
	if !BetaRevision("1.1.26.1", "1.1.27", "2.0.1.54", "beta") {
		t.Fatal("valid public beta revision rejected")
	}
	for _, tt := range []struct{ label, wire, build, channel string }{
		{"1.1.26.1", "1.1.26", "2.0.1.52", "beta"},
		{"1.1.26.1", "1.1.27", "2.0.1.53", "beta"},
		{"1.1.26.1", "1.1.27", "2.0.1.54", "test"},
		{"1.1.26.1", "1.1.27", "2.0.1.55", "stable"},
		{"1.1.026.1", "1.1.27", "2.0.1.54", "beta"},
		{"1.1.26.0", "1.1.27", "2.0.1.54", "beta"},
		{"1.1.26.01", "1.1.27", "2.0.1.54", "beta"},
		{"1.1.26.1", "1.1.26.1", "2.0.1.54", "beta"},
	} {
		if BetaRevision(tt.label, tt.wire, tt.build, tt.channel) {
			t.Errorf("unexpected revision accepted: %+v", tt)
		}
	}
}
