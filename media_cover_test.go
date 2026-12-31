package main

import (
	"bytes"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestMediaCoverDownload(t *testing.T) {
	var picture bytes.Buffer
	if err := png.Encode(&picture, image.NewNRGBA(image.Rect(0, 0, 32, 32))); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/text" {
			w.Write([]byte("not an image"))
			return
		}
		w.Write(picture.Bytes())
	}))
	defer server.Close()
	cache := &mediaCoverCache{client: server.Client()}
	var data []byte
	for i := 0; i < 100 && data == nil; i++ {
		data = cache.get(server.URL + "/cover")
		time.Sleep(10 * time.Millisecond)
	}
	config, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil || config.Width != 192 {
		t.Fatalf("cover: %v %+v", err, config)
	}
	if _, err = cache.fetch(server.URL + "/text"); err == nil {
		t.Fatal("accepted a non-image")
	}
}

func TestMediaCoverRejectsUnsafeAddresses(t *testing.T) {
	for _, address := range []string{"127.0.0.1:443", "10.0.0.2:443", "192.168.1.1:443", "169.254.169.254:443", "100.64.0.1:443", "[::1]:443", "[::ffff:127.0.0.1]:443"} {
		if publicMediaAddress("tcp", address, nil) == nil {
			t.Errorf("accepted %s", address)
		}
	}
	if err := publicMediaAddress("tcp", "93.184.216.34:443", nil); err != nil {
		t.Error(err)
	}
	cache := &mediaCoverCache{client: newMediaCoverClient()}
	for _, address := range []string{"http://example.com/a.png", "file:///etc/passwd", "https://user@example.com/a.png"} {
		if cache.get(address) != nil || len(cache.entries) != 0 {
			t.Errorf("accepted %s", address)
		}
	}
}
