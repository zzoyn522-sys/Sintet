package launcher

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
	"strings"
)

var errRegenerateLoader = errors.New("повреждён или отсутствует файл загрузчика")

// RepairGame checks the current installation without replacing the instance.
func (s *Service) RepairGame(ctx context.Context, id, javaPath string, preview bool) ([]string, error) {
	s.mu.Lock()
	if s.state.Busy || s.state.Running {
		s.mu.Unlock()
		return nil, fmt.Errorf("закройте игру и дождитесь завершения текущей операции")
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	s.cancel = cancel
	old := s.state
	done := make(chan struct{})
	s.done = done
	s.state = State{Busy: true, Repairing: true, Profile: id, Stage: "Проверка файлов Minecraft", Log: old.Log}
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		s.state = State{Log: old.Log}
		s.cancel = nil
		close(done)
		s.mu.Unlock()
	}()

	r, err := s.readReceipt(id)
	if err != nil {
		return nil, fmt.Errorf("не удалось прочитать запись установки Minecraft: %w", err)
	}
	changes, err := s.repairGameFiles(ctx, r, preview)
	if errors.Is(err, errRegenerateLoader) {
		const change = "Файлы выбранной версии Minecraft и загрузчика"
		if preview {
			return []string{change}, nil
		}
		if err = validateInstallIdentity(r.ID, r.Base, r.Loader, r.LoaderVersion); err != nil {
			return nil, err
		}
		s.stage("Восстановление установленного загрузчика")
		if err = s.install(ctx, r.ID, r.Base, r.Loader, r.LoaderVersion, javaPath); err != nil {
			return nil, err
		}
		return []string{change}, nil
	}
	if err != nil {
		return changes, err
	}
	if javaPath != "" && !preview {
		return changes, checkJavaForProfile(ctx, javaPath, r.Profile.JavaVersion.MajorVersion)
	}
	if javaPath != "" {
		return changes, nil
	}
	if info, err := os.Stat(r.Java); err == nil && info.Mode().IsRegular() && info.Size() > 0 {
		if preview {
			return changes, nil
		}
		return changes, checkJavaForProfile(ctx, r.Java, r.Profile.JavaVersion.MajorVersion)
	}
	if !preview {
		java, err := s.ensureJava(ctx, r.Profile.JavaVersion.MajorVersion)
		if err != nil {
			return changes, err
		}
		r.Java = java
		if err := saveJSON(s.receiptPath(id), r); err != nil {
			return changes, err
		}
	}
	return append(changes, "Встроенная Java"), nil
}

func (s *Service) CancelRepair() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.state.Repairing && s.cancel != nil {
		s.cancel()
	}
}

func (s *Service) repairGameFiles(ctx context.Context, r Receipt, preview bool) ([]string, error) {
	var missing []File
	var changes []string
	var generated string
	for _, file := range r.Files {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		path, err := join(s.Root, file.Path)
		if err != nil {
			return nil, err
		}
		if validFile(path, file, true) {
			continue
		}
		changes = append(changes, file.Path)
		if file.URL == "" {
			if generated == "" {
				generated = file.Path
			}
		} else {
			missing = append(missing, file)
		}
	}
	if generated != "" {
		return nil, fmt.Errorf("%w: %s", errRegenerateLoader, generated)
	}
	nativesOK := s.nativeFilesReady(r)
	if !nativesOK {
		changes = append(changes, "Распакованные нативные библиотеки Minecraft")
	}
	if preview || len(changes) == 0 {
		return changes, nil
	}
	if len(missing) > 0 {
		s.stage("Загрузка повреждённых или отсутствующих файлов")
		if err := s.downloadAll(ctx, missing); err != nil {
			return nil, fmt.Errorf("повреждён или отсутствует файл Minecraft: %w", err)
		}
	}
	if !nativesOK || len(r.NativeJars) != 0 || r.AssetIndexID != "" {
		s.stage("Подготовка библиотек и ресурсов Minecraft")
		if err := s.prepare(ctx, &r); err != nil {
			return nil, err
		}
	}
	return changes, nil
}

func (s *Service) nativeFilesReady(r Receipt) bool {
	type archiveEntry struct {
		size uint64
		crc  uint32
	}
	expected := make(map[string]archiveEntry)
	for _, jar := range r.NativeJars {
		path, err := join(s.Root, jar)
		if err != nil {
			return false
		}
		archive, err := zip.OpenReader(path)
		if err != nil {
			return false
		}
		for _, entry := range archive.File {
			if entry.Mode().IsRegular() && !strings.HasPrefix(entry.Name, "META-INF/") {
				expected[entry.Name] = archiveEntry{entry.UncompressedSize64, entry.CRC32}
			}
		}
		archive.Close()
	}
	dir := filepath.Join(s.Root, "natives", r.ID)
	for name, entry := range expected {
		path, err := join(dir, name)
		if err != nil {
			return false
		}
		f, err := os.Open(path)
		if err != nil {
			return false
		}
		hash := crc32.NewIEEE()
		n, err := io.Copy(hash, io.LimitReader(f, int64(entry.size)+1))
		f.Close()
		if err != nil || uint64(n) != entry.size || hash.Sum32() != entry.crc {
			return false
		}
	}
	return true
}
