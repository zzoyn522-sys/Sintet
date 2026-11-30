package worldsync

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

// Active identifies the integrated server's locked session in this instance.
// Guessing from timestamps could select a different save.
func ActiveDirectory(instance string) (string, error) {
	saves := filepath.Join(instance, "saves")
	entries, err := os.ReadDir(saves)
	if err != nil {
		return "", err
	}
	var world string
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		candidate := filepath.Join(saves, entry.Name())
		lock := filepath.Join(candidate, "session.lock")
		info, err := os.Lstat(lock)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		if locked, err := sessionInUse(lock); err != nil {
			return "", err
		} else if !locked {
			continue
		}
		if world != "" {
			return "", errors.New("в сборке открыто несколько миров")
		}
		world = candidate
	}
	if world == "" {
		return "", errors.New("не удалось определить открытый мир Minecraft")
	}
	return world, nil
}

func Active(instance string) (string, int64, error) {
	world, err := ActiveDirectory(instance)
	if err != nil {
		return "", 0, err
	}
	var total int64
	err = filepath.WalkDir(world, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil || entry.IsDir() {
			return walkErr
		}
		if path == filepath.Join(world, "session.lock") {
			return nil
		}
		if !entry.Type().IsRegular() {
			return errors.New("мир содержит ссылку или специальный файл")
		}
		info, err := entry.Info()
		if err == nil {
			total += info.Size()
		}
		return err
	})
	return world, total, err
}

// InUse checks whether Minecraft still holds the session lock.
func InUse(world string) (bool, error) {
	return sessionInUse(filepath.Join(world, "session.lock"))
}
