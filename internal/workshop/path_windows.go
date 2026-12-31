package workshop

import (
	"errors"
	"golang.org/x/sys/windows"
	"os"
)

func ordinaryContentPath(name string, directory bool) error {
	info, err := os.Lstat(name)
	if err != nil {
		return err
	}
	wide, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return err
	}
	attributes, err := windows.GetFileAttributes(wide)
	if err != nil {
		return err
	}
	if attributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 ||
		(directory && !info.IsDir()) || (!directory && !info.Mode().IsRegular()) {
		return errors.New("нужна обычная папка или файл Minecraft")
	}
	return nil
}

func moveLocalFile(source, destination string) error {
	from, err := windows.UTF16PtrFromString(source)
	if err != nil {
		return err
	}
	to, err := windows.UTF16PtrFromString(destination)
	if err != nil {
		return err
	}
	return windows.MoveFileEx(from, to, windows.MOVEFILE_WRITE_THROUGH)
}
