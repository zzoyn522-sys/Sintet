package launcher

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
)

func JavaExecutable() string {
	if runtime.GOOS == "linux" {
		return "java"
	}
	return "java.exe"
}

// Extract only into a fresh private staging directory. Defer symbolic links
// until all regular files are in place so entries cannot redirect writes.
func extractJavaTar(ctx context.Context, archive, dest string) error {
	f, err := os.Open(archive)
	if err != nil {
		return err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	defer gz.Close()
	root, err := os.OpenRoot(dest)
	if err != nil {
		return err
	}
	defer root.Close()
	tr := tar.NewReader(gz)
	var remaining int64 = 1 << 30
	type link struct{ name, target string }
	var links []link
	for n := 0; ; n++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		name := filepath.FromSlash(h.Name)
		if n >= 100000 || !filepath.IsLocal(name) || h.Size < 0 || h.Size > remaining {
			return errors.New("недопустимый архив Java")
		}
		remaining -= h.Size
		if err := root.MkdirAll(filepath.Dir(name), 0755); err != nil {
			return err
		}
		switch h.Typeflag {
		case tar.TypeDir:
			if err := root.MkdirAll(name, 0755); err != nil {
				return err
			}
		case tar.TypeReg:
			mode := os.FileMode(0644)
			if h.Mode&0111 != 0 {
				mode = 0755
			}
			out, err := root.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
			if err != nil {
				return err
			}
			_, err = io.CopyN(out, tr, h.Size)
			closeErr := out.Close()
			if err != nil {
				return err
			}
			if closeErr != nil {
				return closeErr
			}
		case tar.TypeSymlink:
			target := filepath.FromSlash(h.Linkname)
			if filepath.IsAbs(target) || !filepath.IsLocal(filepath.Join(filepath.Dir(name), target)) {
				return errors.New("недопустимая ссылка Java")
			}
			links = append(links, link{name, target})
		default:
			return fmt.Errorf("неподдерживаемая запись Java %q", name)
		}
	}
	if n, err := io.Copy(io.Discard, io.LimitReader(gz, 1<<20)); err != nil {
		return err
	} else if n >= 1<<20 {
		return errors.New("слишком большой хвост архива Java")
	}
	for _, l := range links {
		if err := root.Symlink(l.target, l.name); err != nil {
			return err
		}
	}
	for _, l := range links {
		if _, err := root.Stat(l.name); err != nil {
			return err
		}
	}
	return nil
}
