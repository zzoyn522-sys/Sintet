//go:build windows || linux

package main

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
)

func (a *App) prepareJavaBridge() (string, error) {
	return installGameBridge(a.profiles.root)
}

func installGameBridge(root string) (string, error) {
	hash := sha256.Sum256(gameBridgeBinary)
	dir := filepath.Join(root, "components", "game-bridge", hex.EncodeToString(hash[:]))
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	path := filepath.Join(dir, "sintet-bridge.jar")
	if data, err := os.ReadFile(path); err == nil && sha256.Sum256(data) == hash {
		return path, nil
	}
	f, err := os.CreateTemp(dir, "bridge-*.tmp")
	if err != nil {
		return "", err
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	_, err = f.Write(gameBridgeBinary)
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err == nil {
		err = closeErr
	}
	if err != nil {
		return "", err
	}
	if err = os.Rename(tmp, path); err != nil {
		return "", err
	}
	return path, nil
}
