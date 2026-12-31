package workshop

import (
	"errors"
	"golang.org/x/sys/unix"
	"os"
)

func ordinaryContentPath(name string, directory bool) error {
	info, err := os.Lstat(name)
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 ||
		(directory && !info.IsDir()) || (!directory && !info.Mode().IsRegular()) {
		return errors.New("нужна обычная папка или файл Minecraft")
	}
	return nil
}

func moveLocalFile(source, destination string) error {
	return unix.Renameat2(unix.AT_FDCWD, source, unix.AT_FDCWD, destination, unix.RENAME_NOREPLACE)
}
