package workshop

import (
	"context"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func (m *Manager) downloadOptimization(ctx context.Context, v Version, stage string, progress func(int64, int64)) (string, error) {
	// Modrinth supplies SHA-512 for these JARs. Only reuse content with a
	// strong digest from the catalog and an approved download source.
	expected, err := hex.DecodeString(v.Hash)
	if m.OptimizationCacheDir == "" || v.Algorithm != "sha512" || err != nil || len(expected) != sha512.Size ||
		v.Size <= 0 || v.Size > 256<<20 || len(downloadSources(v)) == 0 {
		return m.download(ctx, v, stage, progress)
	}
	if err := os.MkdirAll(m.OptimizationCacheDir, 0700); err != nil || localDirectory(m.OptimizationCacheDir) != nil {
		return m.download(ctx, v, stage, progress)
	}
	cache := filepath.Join(m.OptimizationCacheDir, hex.EncodeToString(expected)+".jar")
	if digest, err := copyCachedOptimization(ctx, cache, stage, v); err == nil {
		progress(v.Size, v.Size)
		return digest, nil
	}
	digest, err := m.download(ctx, v, stage, progress)
	if err != nil {
		return "", err
	}
	saveOptimizationCache(ctx, stage, cache)
	return digest, nil
}

func copyCachedOptimization(ctx context.Context, cache, stage string, v Version) (string, error) {
	info, err := os.Lstat(cache)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() || info.Size() != v.Size {
		return "", errors.New("неверный размер файла в кэше")
	}
	from, err := os.Open(cache)
	if err != nil {
		return "", err
	}
	defer from.Close()
	to, err := os.OpenFile(stage, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return "", err
	}
	expected := sha512.New()
	digest := sha256.New()
	read := io.LimitReader(contextArchiveReader{ctx, from}, v.Size+1)
	n, err := io.Copy(io.MultiWriter(to, expected, digest), read)
	if err = errors.Join(err, to.Close()); err != nil || n != v.Size || !strings.EqualFold(v.Hash, hex.EncodeToString(expected.Sum(nil))) {
		_ = os.Remove(stage)
		return "", errors.Join(err, errors.New("файл в кэше не прошёл проверку"))
	}
	return hex.EncodeToString(digest.Sum(nil)), nil
}

func saveOptimizationCache(ctx context.Context, stage, cache string) {
	from, err := os.Open(stage)
	if err != nil {
		return
	}
	defer from.Close()
	pending, err := os.CreateTemp(filepath.Dir(cache), ".download-*")
	if err != nil {
		return
	}
	defer os.Remove(pending.Name())
	_, err = io.Copy(pending, contextArchiveReader{ctx, from})
	if err = errors.Join(err, pending.Close()); err == nil {
		if existing, statErr := os.Lstat(cache); statErr == nil && existing.Mode().IsRegular() {
			_ = os.Remove(cache)
		}
		_ = os.Rename(pending.Name(), cache)
	}
}
