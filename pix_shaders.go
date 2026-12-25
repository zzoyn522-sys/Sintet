package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf16"

	"sintet/internal/accountfiles"
	"sintet/internal/workshop"
)

const pixShaderConfigLimit = 64 << 10

type PixShaderChange struct {
	Previous []byte `json:"previous"`
	Revision string `json:"revision"`
}

func pixRevision(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func withPixShaderSelection(data []byte, pack string, enabled bool) []byte {
	var escaped strings.Builder
	for _, ch := range utf16.Encode([]rune(pack)) {
		if ch > 126 || ch < 32 || strings.ContainsRune(" :=!#\\", rune(ch)) {
			fmt.Fprintf(&escaped, "\\u%04x", ch)
		} else {
			escaped.WriteByte(byte(ch))
		}
	}
	var output strings.Builder
	lines := strings.Split(strings.TrimRight(string(data), "\r\n"), "\n")
	for _, line := range lines {
		key := strings.TrimLeft(line, " \t\f")
		if (pack != "" && strings.HasPrefix(key, "shaderPack=")) || strings.HasPrefix(key, "enableShaders=") {
			continue
		}
		output.WriteString(strings.TrimSuffix(line, "\r"))
		output.WriteByte('\n')
	}
	if pack != "" {
		fmt.Fprintf(&output, "shaderPack=%s\n", escaped.String())
	}
	fmt.Fprintf(&output, "enableShaders=%t\n", enabled)
	return []byte(output.String())
}

func (a *App) PixSetIrisShader(targetID, filename string, enabled bool) (PixShaderChange, error) {
	var change PixShaderChange
	if enabled && filename == "" {
		return change, errors.New("выбери установленный шейдер")
	}
	if a.sharedWorkshopID(targetID) != "" {
		return change, errors.New("выбери локальную сборку")
	}
	err := a.changeLocalWorkshop(targetID, func(target workshop.Target) error {
		root, err := os.OpenRoot(target.Directory)
		if err != nil {
			return err
		}
		defer root.Close()
		if enabled {
			if filepath.Base(filename) != filename || !strings.EqualFold(filepath.Ext(filename), ".zip") || strings.ContainsAny(filename, "/\\:\r\n") {
				return errors.New("недопустимое имя шейдера")
			}
			info, err := root.Lstat(filepath.Join("shaderpacks", filename))
			if err != nil || !info.Mode().IsRegular() {
				return errors.New("шейдер не найден или отключён")
			}
		}
		original, err := readPixIrisConfig(root)
		if errors.Is(err, os.ErrNotExist) {
			if !pixHasIris(target.Directory) {
				return errors.New("сначала установи Iris")
			}
			if err := root.MkdirAll("config", 0700); err != nil {
				return err
			}
		} else if err != nil {
			return err
		}
		next := withPixShaderSelection(original, filename, enabled)
		if len(next) > pixShaderConfigLimit {
			return errors.New("конфигурация Iris слишком большая")
		}
		if err := accountfiles.Write(filepath.Join(target.Directory, "config", "iris.properties"), next); err != nil {
			return err
		}
		change = PixShaderChange{Previous: original, Revision: pixRevision(next)}
		return nil
	})
	return change, err
}

func (a *App) PixRestoreIrisShader(targetID, revision string, previous []byte) (bool, error) {
	if len(previous) > pixShaderConfigLimit || len(revision) != sha256.Size*2 {
		return false, errors.New("неверная запись отката шейдера")
	}
	var restored bool
	err := a.changeLocalWorkshop(targetID, func(target workshop.Target) error {
		root, err := os.OpenRoot(target.Directory)
		if err != nil {
			return err
		}
		defer root.Close()
		current, err := readPixIrisConfig(root)
		if err != nil {
			return err
		}
		if pixRevision(current) != revision {
			return nil
		}
		if previous == nil {
			if err := root.Remove(filepath.Join("config", "iris.properties")); err != nil {
				return err
			}
		} else if err := accountfiles.Write(filepath.Join(target.Directory, "config", "iris.properties"), previous); err != nil {
			return err
		}
		restored = true
		return nil
	})
	return restored, err
}

func readPixIrisConfig(root *os.Root) ([]byte, error) {
	if info, err := root.Lstat("config"); err != nil {
		return nil, err
	} else if !info.IsDir() {
		return nil, errors.New("не удалось открыть папку конфигурации Iris")
	}
	path := filepath.Join("config", "iris.properties")
	if info, err := root.Lstat(path); err != nil {
		return nil, err
	} else if !info.Mode().IsRegular() {
		return nil, errors.New("не удалось открыть конфигурацию Iris")
	}
	file, err := root.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	content, err := io.ReadAll(io.LimitReader(file, pixShaderConfigLimit+1))
	if err != nil || len(content) > pixShaderConfigLimit {
		return nil, errors.New("не удалось прочитать конфигурацию Iris")
	}
	return content, nil
}

func pixHasIris(directory string) bool {
	mods := filepath.Join(directory, "mods")
	files, err := os.ReadDir(mods)
	if err != nil {
		return false
	}
	for _, file := range files {
		if file.Type().IsRegular() && strings.EqualFold(filepath.Ext(file.Name()), ".jar") {
			for _, id := range workshop.ModIDs(filepath.Join(mods, file.Name())) {
				if strings.EqualFold(id, "iris") {
					return true
				}
			}
		}
	}
	return false
}
