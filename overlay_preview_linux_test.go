package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLinuxPreviewResolution(t *testing.T) {
	for _, tc := range []struct{ input, want int }{
		{-1, 704}, {0, 704}, {704, 704}, {705, 960}, {960, 960}, {961, 1280},
		{1280, 1280}, {1281, 1600}, {1601, 1920}, {1920, 1920}, {1000000, 1920},
	} {
		if got := linuxPreviewWidth(tc.input); got != tc.want {
			t.Fatalf("%d: got %d want %d", tc.input, got, tc.want)
		}
	}
	for _, w := range []int{704, 960, 1280, 1600, 1920} {
		h := w * 9 / 16
		if p := linuxPreviewPointer([4]int{9, 65535, 65535, 0}, w, h); p != ([4]int{1, w - 1, h - 1, 0}) {
			t.Fatal(w, p)
		}
		if p := linuxPreviewPointer([4]int{8, -700, 10000000, 0}, w, h); p != ([4]int{0, 0, h - 1, 0}) {
			t.Fatal(w, p)
		}
		if p := linuxPreviewPointer([4]int{2, 32, 19, 0}, w, h); p != ([4]int{2, 32, 19, 0}) {
			t.Fatal(w, p)
		}
	}
	var log linuxPreviewLog
	data := []byte(strings.Repeat("x", 5000))
	n, err := log.Write(data)
	if err != nil || n != len(data) || len(log.data) != 4096 {
		t.Fatal(n, err, len(log.data))
	}
}

func TestLinuxOverlayPreviewProtocol(t *testing.T) {
	var a App
	a.OverlayPreviewInput([][4]int{{0, 4, 2, 0}})
	w := httptest.NewRecorder()
	a.serveOverlayPreview(w, httptest.NewRequest("GET", "/overlay-preview/frame", nil))
	if w.Code != http.StatusNoContent {
		t.Fatal(w.Code)
	}
	w = httptest.NewRecorder()
	a.serveOverlayPreview(w, httptest.NewRequest("POST", "/overlay-preview/frame", nil))
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatal(w.Code)
	}
	t.Setenv("SINTET_OVERLAY_IPC_SECRET", "private")
	t.Setenv("SINTET_PREVIEW_WIDTH", "999999")
	t.Setenv("XDG_RUNTIME_DIR", "/run/example")
	env := strings.Join(overlayHelperEnv("style", "/x/font.ttf", "en"), "\n")
	if strings.Contains(env, "private") || strings.Contains(env, "SINTET_PREVIEW_WIDTH=") || !strings.Contains(env, "XDG_RUNTIME_DIR=/run/example") {
		t.Fatal("helper inherited unexpected environment")
	}
	if p := a.overlayFontPath(false); p != "" {
		t.Fatal(p)
	}
}
