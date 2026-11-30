package launcher

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
)

func TestRepairRestoresAssetIndexWithoutReinstall(t *testing.T) {
	root := t.TempDir()
	service := New(root)
	const indexPath = "assets/indexes/19.json"
	index := []byte(`{"objects":{}}`)
	sum := sha256.Sum256(index)
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		requests.Add(1)
		if req.URL.Path != "/index" {
			t.Errorf("unexpected download %q", req.URL.Path)
			http.NotFound(w, req)
			return
		}
		_, _ = w.Write(index)
	}))
	defer server.Close()

	r := Receipt{
		ID: "build-test", Base: "1.21.4", Loader: "fabric", AssetIndexID: "19",
		Files: []File{
			{Path: indexPath, URL: server.URL + "/index", Size: int64(len(index)), SHA256: hex.EncodeToString(sum[:])},
			{Path: "libraries/healthy.jar", URL: server.URL + "/healthy", Size: 4},
		},
	}
	world := filepath.Join(root, "instances", r.ID, "saves", "World", "level.dat")
	for path, data := range map[string][]byte{
		filepath.Join(root, "libraries", "healthy.jar"): []byte("okay"),
		filepath.Join(root, indexPath):                  []byte(`{"objects":42}`),
		world:                                           []byte("world data"),
	} {
		if err := save(path, data); err != nil {
			t.Fatal(err)
		}
	}
	if err := saveJSON(service.receiptPath(r.ID), r); err != nil {
		t.Fatal(err)
	}
	if profiles := service.Installations(); len(profiles) != 1 || profiles[0].ID != r.ID {
		t.Fatalf("damaged install disappeared: %+v", profiles)
	}
	preview, err := service.RepairGame(context.Background(), r.ID, "", true)
	if err != nil || !reflect.DeepEqual(preview, []string{indexPath, "Встроенная Java"}) || requests.Load() != 0 {
		t.Fatalf("unexpected repair preview %v, requests = %d, err = %v", preview, requests.Load(), err)
	}
	for i, expected := range [][]string{{indexPath}, nil} {
		changes, err := service.repairGameFiles(context.Background(), r, false)
		if err != nil || !reflect.DeepEqual(changes, expected) || requests.Load() != 1 {
			t.Fatalf("attempt %d: changes %v, requests = %d, err = %v", i, changes, requests.Load(), err)
		}
	}
	if data, err := os.ReadFile(world); err != nil || string(data) != "world data" {
		t.Fatalf("world content changed: %q, %v", data, err)
	}
	if err := os.Remove(filepath.Join(root, indexPath)); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	service.launch(ctx, cancel, r, "Player", LaunchOptions{JavaPath: filepath.Join(root, "absent-java.exe")})
	if requests.Load() != 2 || !strings.Contains(service.Logs(), "восстановлено перед запуском: 1") {
		t.Fatalf("automatic startup repair did not run: requests = %d, log = %s", requests.Load(), service.Logs())
	}
}

func TestRepairReextractsCorruptNative(t *testing.T) {
	service := New(t.TempDir())
	r := Receipt{ID: "1.21.4", Base: "1.21.4", Loader: "vanilla", NativeJars: []string{"native.zip"}}
	file, err := os.Create(filepath.Join(service.Root, "native.zip"))
	if err != nil {
		t.Fatal(err)
	}
	archive := zip.NewWriter(file)
	entry, err := archive.Create("lwjgl.dll")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fmt.Fprint(entry, "expected"); err != nil {
		t.Fatal(err)
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(service.Root, "natives", r.ID, "lwjgl.dll")
	if err := save(path, []byte("wrongDLL")); err != nil {
		t.Fatal(err)
	}
	if _, err := service.repairGameFiles(context.Background(), r, false); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "expected" {
		t.Fatalf("native file not restored: %q, %v", data, err)
	}
}
