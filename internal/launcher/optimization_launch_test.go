package launcher

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOptimizationProbeOptionsSkipOnboardingWithoutChangingGraphics(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "options.txt")
	if err := os.WriteFile(file, []byte("onboardAccessibility:true\r\nfullscreen:true\r\nrenderDistance:24\r\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := prepareOptimizationProbeOptions(dir); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(file)
	if err != nil || !strings.Contains(string(got), "onboardAccessibility:false\r\nfullscreen:true\r\nrenderDistance:24\r\n") {
		t.Fatalf("unexpected probe settings: %q (%v)", got, err)
	}
}
