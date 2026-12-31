package worldsync

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"slices"
	"strings"

	"sintet/internal/packsync"
)

const (
	ChunkSize   = 4 << 20
	MaxFiles    = 200_000
	MaxBytes    = 32 << 30
	MaxManifest = 64 << 20
)

type File struct {
	Path   string   `json:"path"`
	Size   int64    `json:"size"`
	Chunks []string `json:"chunks"`
}

type Manifest struct {
	Format     int    `json:"format"`
	PackDigest string `json:"packDigest"`
	Files      []File `json:"files"`
	Digest     string `json:"digest"`
}

// Scan reads a single world after Minecraft has finished saving and closed it.
// Blocks saved in cache can be reused between subsequent revisions.
func Scan(ctx context.Context, world, cache, packDigest string) (Manifest, error) {
	if !validDigest(packDigest) {
		return Manifest{}, errors.New("сначала подготовь сборку мира")
	}
	info, err := os.Lstat(world)
	if err != nil {
		return Manifest{}, err
	}
	if !info.IsDir() {
		return Manifest{}, errors.New("папка мира недоступна")
	}
	root, err := os.OpenRoot(world)
	if err != nil {
		return Manifest{}, err
	}
	defer root.Close()

	m := Manifest{Format: 1, PackDigest: packDigest}
	buffer := make([]byte, ChunkSize)
	var total int64
	err = fs.WalkDir(root.FS(), ".", func(name string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if name == "." {
			return nil
		}
		if !packsync.PortablePath(name) {
			return fmt.Errorf("недопустимое имя в папке мира: %s", name)
		}
		if entry.IsDir() || strings.EqualFold(name, "session.lock") && entry.Type().IsRegular() {
			return nil
		}
		if !entry.Type().IsRegular() {
			return fmt.Errorf("файл мира %s не является обычным файлом", name)
		}
		if len(m.Files) == MaxFiles {
			return errors.New("в мире слишком много файлов")
		}
		file, err := scanFile(ctx, root, name, cache, buffer, MaxBytes-total)
		if err != nil {
			return err
		}
		total += file.Size
		m.Files = append(m.Files, file)
		return nil
	})
	if err != nil {
		return Manifest{}, err
	}
	// A directory walk is sorted by component, not necessarily by full path.
	sortFiles(m.Files)
	raw, err := m.unsigned()
	if err != nil {
		return Manifest{}, err
	}
	m.Digest = digest(raw)
	if _, err := m.Blocks(); err != nil {
		return Manifest{}, err
	}
	return m, nil
}

func scanFile(ctx context.Context, root *os.Root, name, cache string, buffer []byte, limit int64) (File, error) {
	file := File{Path: name, Chunks: []string{}}
	source, err := root.Open(name)
	if err != nil {
		return file, err
	}
	defer source.Close()
	before, err := source.Stat()
	if err != nil {
		return file, err
	}
	if !before.Mode().IsRegular() || before.Size() > limit {
		return file, fmt.Errorf("снимок мира превышает лимит или файл недоступен: %s", name)
	}
	file.Size = before.Size()
	for offset := int64(0); offset < file.Size; {
		if err := ctx.Err(); err != nil {
			return file, err
		}
		block := buffer[:min(ChunkSize, file.Size-offset)]
		if _, err := io.ReadFull(source, block); err != nil {
			return file, err
		}
		hash := digest(block)
		metadata := blockMetadata(hash, int64(len(block)))
		if err := cacheBlock(ctx, cache, metadata, block); err != nil {
			return file, err
		}
		file.Chunks = append(file.Chunks, hash)
		offset += int64(len(block))
	}
	after, err := root.Lstat(name)
	if err != nil || !os.SameFile(before, after) || after.Size() != before.Size() || !after.ModTime().Equal(before.ModTime()) {
		return file, fmt.Errorf("файл мира изменился во время чтения: %s", name)
	}
	return file, nil
}

// Blocks validates the manifest and returns the unique blocks to fetch and their sizes.
func (m Manifest) Blocks() (map[string]int64, error) {
	if m.Format != 1 || len(m.Files) > MaxFiles || !validDigest(m.PackDigest) || !validDigest(m.Digest) {
		return nil, errors.New("некорректный манифест мира")
	}
	blocks := make(map[string]int64)
	paths := make(map[string]bool)
	spellings := make(map[string]string)
	var total int64
	var previous string
	hasLevel := false
	for _, f := range m.Files {
		if !packsync.PortablePath(f.Path) || strings.EqualFold(strings.SplitN(f.Path, "/", 2)[0], "session.lock") || f.Path <= previous || f.Size < 0 || f.Size > MaxBytes-total {
			return nil, errors.New("некорректный путь или размер файла мира")
		}
		key := strings.ToLower(f.Path)
		if _, collision := paths[key]; collision {
			return nil, fmt.Errorf("совпадающие пути в снимке: %s", f.Path)
		}
		paths[key] = true
		spellings[key] = f.Path
		for parent := strings.LastIndexByte(f.Path, '/'); parent >= 0; parent = strings.LastIndexByte(f.Path[:parent], '/') {
			key = strings.ToLower(f.Path[:parent])
			if spelling, seen := spellings[key]; paths[key] || seen && spelling != f.Path[:parent] {
				return nil, fmt.Errorf("совпадающие пути в снимке: %s", f.Path)
			}
			paths[key] = false
			spellings[key] = f.Path[:parent]
		}
		if int64(len(f.Chunks)) != (f.Size+ChunkSize-1)/ChunkSize {
			return nil, errors.New("неверное число блоков файла мира")
		}
		for i, hash := range f.Chunks {
			size := min(ChunkSize, f.Size-int64(i)*ChunkSize)
			if stored, ok := blocks[hash]; !validDigest(hash) || ok && stored != size {
				return nil, errors.New("некорректный блок файла мира")
			}
			blocks[hash] = size
		}
		total += f.Size
		hasLevel = hasLevel || f.Path == "level.dat" && f.Size > 0
		previous = f.Path
	}
	if !hasLevel {
		return nil, errors.New("в снимке отсутствует level.dat")
	}
	raw, err := m.unsigned()
	if err != nil || digest(raw) != m.Digest {
		return nil, errors.New("контрольная сумма манифеста мира не совпала")
	}
	return blocks, nil
}

func (m Manifest) unsigned() ([]byte, error) {
	m.Digest = ""
	data, err := json.Marshal(m)
	if len(data) > MaxManifest {
		return nil, errors.New("манифест мира слишком большой")
	}
	return data, err
}

func digest(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func validDigest(value string) bool {
	return len(value) == 64 && strings.Trim(value, "0123456789abcdef") == ""
}

func blockMetadata(hash string, size int64) packsync.File {
	return packsync.File{Path: "блок мира", Size: size, SHA256: hash}
}

func sortFiles(files []File) {
	slices.SortFunc(files, func(a, b File) int { return strings.Compare(a.Path, b.Path) })
}
