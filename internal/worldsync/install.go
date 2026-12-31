package worldsync

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"

	"sintet/internal/packsync"
)

func cacheBlock(ctx context.Context, cache string, file packsync.File, block []byte) error {
	if packsync.ValidCached(cache, file) {
		return nil
	}
	return packsync.CopyVerified(ctx, bytes.NewReader(block), cache, file, nil)
}

// Receive downloads the missing blocks into the cache. Valid blocks can be
// reused after an interruption. The fetcher must only serve the selected revision.
func Receive(ctx context.Context, m Manifest, cache string, fetch func(context.Context, string) (io.ReadCloser, error)) error {
	blocks, err := m.Blocks()
	if err != nil {
		return err
	}
	for _, hash := range slices.Sorted(maps.Keys(blocks)) {
		if err := ctx.Err(); err != nil {
			return err
		}
		metadata := blockMetadata(hash, blocks[hash])
		if packsync.ValidCached(cache, metadata) {
			continue
		}
		source, err := fetch(ctx, hash)
		if err != nil {
			return err
		}
		err = errors.Join(packsync.CopyVerified(ctx, source, cache, metadata, nil), source.Close())
		if err != nil {
			return err
		}
	}
	return nil
}

// Install assembles a verified revision in a temporary folder next to saves,
// outside the Minecraft world list, then publishes it under a fresh name.
func Install(ctx context.Context, m Manifest, expectedPack, cache, saves string, prepare ...func(string) error) (string, error) {
	if m.PackDigest != expectedPack {
		return "", errors.New("мир требует другую ревизию сборки")
	}
	blocks, err := m.Blocks()
	if err != nil {
		return "", err
	}
	info, err := os.Lstat(saves)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", errors.New("saves должна быть обычной папкой")
	}
	stage, err := os.MkdirTemp(filepath.Dir(saves), ".sintet-world-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(stage)
	root, err := os.OpenRoot(stage)
	if err != nil {
		return "", err
	}
	err = errors.Join(assemble(ctx, root, m.Files, blocks, cache), root.Close())
	if err != nil {
		return "", err
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	for _, transform := range prepare {
		if err := transform(stage); err != nil {
			return "", err
		}
	}
	// The random suffix is inherited from the staging directory. Each installation
	// gets its own folder, so a retry cannot replace a world that has since been played.
	destination := filepath.Join(saves, "Sintet-"+m.Digest[:12]+filepath.Base(stage)[len(".sintet-world"):])
	if _, err := os.Lstat(destination); !errors.Is(err, os.ErrNotExist) {
		return "", errors.New("папка полученного мира уже существует")
	}
	if err := os.Rename(stage, destination); err != nil {
		return "", err
	}
	return destination, nil
}

func assemble(ctx context.Context, root *os.Root, files []File, blocks map[string]int64, cache string) error {
	buffer := make([]byte, ChunkSize+1)
	for _, f := range files {
		if err := ctx.Err(); err != nil {
			return err
		}
		local := filepath.FromSlash(f.Path)
		if err := root.MkdirAll(filepath.Dir(local), 0700); err != nil {
			return err
		}
		out, err := root.OpenFile(local, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return err
		}
		err = errors.Join(writeBlocks(ctx, out, f, blocks, cache, buffer), out.Close())
		if err != nil {
			return fmt.Errorf("сборка файла мира %s: %w", f.Path, err)
		}
	}
	return nil
}

func writeBlocks(ctx context.Context, out *os.File, f File, blocks map[string]int64, cache string, buffer []byte) error {
	for _, hash := range f.Chunks {
		if err := ctx.Err(); err != nil {
			return err
		}
		source, err := os.Open(filepath.Join(cache, hash))
		if err != nil {
			return err
		}
		block := buffer[:blocks[hash]+1]
		n, readErr := io.ReadFull(source, block)
		closeErr := source.Close()
		if readErr != io.ErrUnexpectedEOF || int64(n) != blocks[hash] || digest(block[:n]) != hash {
			return errors.New("контрольная сумма блока мира не совпала")
		}
		if closeErr != nil {
			return closeErr
		}
		if _, err := out.Write(block[:n]); err != nil {
			return err
		}
	}
	return out.Sync()
}
