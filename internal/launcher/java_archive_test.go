package launcher

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func javaFixture(t *testing.T, name string, kind byte, link string) string {
	t.Helper()
	file := filepath.Join(t.TempDir(), "jdk.tar.gz")
	out, err := os.Create(file)
	if err != nil {
		t.Fatal(err)
	}
	gzipOut := gzip.NewWriter(out)
	archive := tar.NewWriter(gzipOut)
	if err := archive.WriteHeader(&tar.Header{Name: name, Mode: 0755, Typeflag: kind, Linkname: link}); err != nil {
		t.Fatal(err)
	}
	for _, err := range []error{archive.Close(), gzipOut.Close(), out.Close()} {
		if err != nil {
			t.Fatal(err)
		}
	}
	return file
}
func TestJavaTarBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name string
		kind byte
		link string
	}{
		{"../escape", tar.TypeReg, ""}, {"/escape", tar.TypeReg, ""}, {"jdk/bin/java", tar.TypeSymlink, "../../../escape"}, {"jdk/link", tar.TypeLink, "/escape"}, {"pipe", tar.TypeFifo, ""},
	} {
		if err := extractJavaTar(context.Background(), javaFixture(t, tc.name, tc.kind, tc.link), t.TempDir()); err == nil {
			t.Errorf("accepted %+v", tc)
		}
	}
	dir := t.TempDir()
	if err := extractJavaTar(context.Background(), javaFixture(t, "jdk/bin/java", tar.TypeReg, ""), dir); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(filepath.Join(dir, "jdk", "bin", "java"))
	if err != nil || runtime.GOOS == "linux" && info.Mode()&0111 == 0 {
		t.Fatalf("java mode: %v, %v", info, err)
	}
}
