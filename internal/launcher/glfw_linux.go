package launcher

import (
	"archive/zip"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// LWJGL resolves the public org.lwjgl.glfw.libname option before its bundled
// library. Keep GLFW itself from the game's verified Linux native artifact.
func (s *Service) prepareGLFW(r Receipt, args []string) (string, func(), error) {
	skip := func(msg string) (string, func(), error) { return "", nil, errors.New(msg) }
	for _, v := range args {
		if strings.HasPrefix(v, "-Dorg.lwjgl.glfw.libname=") {
			return skip("используется свой GLFW")
		}
	}
	var jar string
	for _, f := range r.Files {
		if strings.HasPrefix(f.Path, "libraries/org/lwjgl/lwjgl-glfw/") && strings.HasSuffix(f.Path, "-natives-linux.jar") && f.SHA1 != "" {
			p, err := join(s.Root, f.Path)
			if err == nil && validFile(p, f, true) {
				jar = p
				break
			}
		}
	}
	if jar == "" {
		return skip("нет поддерживаемой библиотеки GLFW")
	}
	exe, err := os.Executable()
	if err != nil {
		return "", nil, err
	}
	path := filepath.Join(filepath.Dir(exe), "libsintet-glfw.so")
	if _, err = os.Stat(path); err != nil {
		return skip("не установлен libsintet-glfw.so")
	}
	dir, err := os.MkdirTemp(s.Root, ".hud-")
	if err != nil {
		return "", nil, err
	}
	ok := false
	defer func() {
		if !ok {
			os.RemoveAll(dir)
		}
	}()
	if err = copyHUDLib(path, filepath.Join(dir, "libsintet-glfw.so")); err != nil {
		return "", nil, err
	}
	z, err := zip.OpenReader(jar)
	if err != nil {
		return "", nil, err
	}
	defer z.Close()
	file, err := z.Open("linux/x64/org/lwjgl/glfw/libglfw.so")
	if err != nil {
		return skip("неподдерживаемый формат GLFW")
	}
	defer file.Close()
	if err = writeHUDLib(file, filepath.Join(dir, "libglfw.so.3")); err != nil {
		return "", nil, err
	}
	ok = true
	return filepath.Join(dir, "libsintet-glfw.so"), func() { os.RemoveAll(dir) }, nil
}
func copyHUDLib(src, dst string) error {
	f, err := os.Open(src)
	if err != nil {
		return err
	}
	defer f.Close()
	return writeHUDLib(f, dst)
}
func writeHUDLib(src io.Reader, path string) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0700)
	if err != nil {
		return err
	}
	n, err := io.Copy(f, io.LimitReader(src, 16<<20))
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if n == 0 || n >= 16<<20 {
		return errors.New("неверный размер GLFW")
	}
	return closeErr
}
