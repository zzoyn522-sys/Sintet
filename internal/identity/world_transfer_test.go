package identity

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestWorldTransferKeepsUploadFileOpenForCaller(t *testing.T) {
	const data = "world block"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got, err := io.ReadAll(r.Body)
		if r.Method != http.MethodPut || err != nil || string(got) != data {
			t.Errorf("invalid upload: %s, %q, %v", r.Method, got, err)
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"ok":true}`)
	}))
	defer srv.Close()

	file, err := os.Create(filepath.Join(t.TempDir(), "block"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if _, err := file.WriteString(data); err != nil {
		t.Fatal(err)
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	client := New(srv.URL, "")
	client.credential = &credential{Token: "test-token"}
	body, err := client.WorldTransferRequest(context.Background(), http.MethodPut,
		"/api/world-transfer/00000000-0000-4000-8000-000000000001/manifest", file)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.Copy(io.Discard, body); err != nil {
		t.Fatal(err)
	}
	if err := body.Close(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatalf("HTTP closed the caller's file: %v", err)
	}
}
