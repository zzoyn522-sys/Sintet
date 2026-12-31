package launcher

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"time"
)

type InstanceBackupSettings struct {
	Directory string   `json:"directory"`
	Keep      int      `json:"keep"`
	All       bool     `json:"all"`
	Profiles  []string `json:"profiles"`
	Items     []string `json:"items"`
	ModList   bool     `json:"modList"`
}

func (s InstanceBackupSettings) Validate(enabled bool) error {
	if s.Keep < 1 || s.Keep > 100 || len(s.Profiles) > 4096 {
		return errors.New("Некорректные параметры резервного копирования")
	}
	if s.Directory != "" && (!filepath.IsAbs(s.Directory) || filepath.VolumeName(s.Directory)+string(os.PathSeparator) == filepath.Clean(s.Directory)) {
		return errors.New("Выбери отдельную папку для резервных копий")
	}
	for _, id := range s.Profiles {
		if validateID(id) != nil {
			return errors.New("Некорректная сборка в настройках копирования")
		}
	}
	for _, item := range s.Items {
		if !slices.Contains([]string{"worlds", "configs", "mods", "resources", "shaders", "launcher"}, item) {
			return errors.New("Неизвестный тип файлов для резервной копии")
		}
	}
	if enabled && (len(s.Items) == 0 || !s.All && len(s.Profiles) == 0) {
		return errors.New("Выбери сборки и содержимое резервной копии")
	}
	return nil
}

func (s InstanceBackupSettings) Root(gameDirectory string) string {
	if s.Directory == "" {
		return filepath.Join(gameDirectory, "World Backups")
	}
	return filepath.Clean(s.Directory)
}

const instanceBackupStamp = "20060102T150405.000000000Z"

var instanceBackupBucket = regexp.MustCompile(`^instance-(?:v2-)?[a-f0-9]{24}$`)

func instanceBackupDirectoryName(source string) string {
	source = filepath.Clean(source)
	prefix := "instance-"
	if runtime.GOOS == "windows" {
		source = strings.ToLower(source)
	} else {
		// Keep possibly mixed historical Linux backups untouched. A new namespace
		// prevents rotation from deleting snapshots of another case-sensitive path.
		prefix += "v2-"
	}
	key := sha256.Sum256([]byte(source))
	return fmt.Sprintf("%s%x", prefix, key[:12])
}

func instanceCopies(dir string) ([]string, error) {
	rows, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var copies []string
	for _, entry := range rows {
		if entry.Type().IsRegular() && worldBackupName.MatchString(entry.Name()) {
			copies = append(copies, entry.Name())
		}
	}
	return copies, nil
}

func LastInstanceBackup(root string) time.Time {
	var latest time.Time
	parent := filepath.Join(root, "Instances")
	dirs, _ := os.ReadDir(parent)
	for _, dir := range dirs {
		if !dir.IsDir() || !instanceBackupBucket.MatchString(dir.Name()) {
			continue
		}
		copies, _ := instanceCopies(filepath.Join(parent, dir.Name()))
		if len(copies) == 0 {
			continue
		}
		if date, err := time.Parse(instanceBackupStamp+".zip", copies[len(copies)-1]); err == nil && date.After(latest) {
			latest = date
		}
	}
	return latest
}

type backupModEntry struct {
	File   string `json:"file"`
	SHA256 string `json:"sha256"`
}

type backupContents struct {
	ctx   context.Context
	root  *os.Root
	zip   *zip.Writer
	count int
	mods  []backupModEntry
}

func (b *backupContents) writeJSON(name string, value any) error {
	entry, err := b.zip.Create(name)
	if err != nil {
		return err
	}
	return json.NewEncoder(entry).Encode(value)
}

func (b *backupContents) add(name string, entry fs.DirEntry, listMods bool) error {
	if err := b.ctx.Err(); err != nil {
		return err
	}
	if entry.IsDir() || !entry.Type().IsRegular() || entry.Name() == "session.lock" {
		return nil
	}
	source, err := b.root.Open(name)
	if err != nil {
		return err
	}
	defer source.Close()
	before, err := source.Stat()
	if err != nil {
		return err
	}
	if !before.Mode().IsRegular() {
		return fmt.Errorf("файл изменился: %s", name)
	}
	hash := sha256.New()
	var output io.Writer = hash
	if !listMods {
		out, err := b.zip.Create(name)
		if err != nil {
			return err
		}
		output = out
	}
	n, err := io.Copy(output, worldBackupReader{b.ctx, source})
	if err != nil {
		return err
	}
	after, err := source.Stat()
	if err != nil {
		return err
	}
	if n != before.Size() || after.Size() != before.Size() || !after.ModTime().Equal(before.ModTime()) {
		return fmt.Errorf("файл изменился во время копирования: %s", name)
	}
	if listMods {
		b.mods = append(b.mods, backupModEntry{File: name, SHA256: hex.EncodeToString(hash.Sum(nil))})
	}
	b.count++
	return nil
}

func (b *backupContents) include(name string, modsOnly, listMods bool) error {
	info, err := b.root.Lstat(name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return nil
	}
	return fs.WalkDir(b.root.FS(), name, func(filename string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if err := b.ctx.Err(); err != nil {
			return err
		}
		if modsOnly {
			lower := strings.ToLower(entry.Name())
			if !strings.HasSuffix(lower, ".jar") && !strings.HasSuffix(lower, ".jar.disabled") {
				return nil
			}
		}
		return b.add(filename, entry, listMods)
	})
}

func backupPaths(items []string) []string {
	var paths []string
	if slices.Contains(items, "worlds") {
		paths = append(paths, "saves")
	}
	if slices.Contains(items, "configs") {
		paths = append(paths, "config", "defaultconfigs", "options.txt", "optionsof.txt", "optionsshaders.txt")
	}
	if slices.Contains(items, "mods") {
		paths = append(paths, "mods")
	}
	if slices.Contains(items, "resources") {
		paths = append(paths, "resourcepacks")
	}
	if slices.Contains(items, "shaders") {
		paths = append(paths, "shaderpacks")
	}
	return paths
}

// SaveInstanceBackup writes an archive atomically and rotates only archives in
// the directory owned by this instance. A zero interval forces a fresh copy.
func SaveInstanceBackup(ctx context.Context, instance, backupRoot string, profile InstalledProfile, settings Settings, prefs InstanceBackupSettings, interval time.Duration, now time.Time) (bool, error) {
	if err := prefs.Validate(true); err != nil {
		return false, err
	}
	source, err := filepath.EvalSymlinks(instance)
	if err != nil {
		return false, err
	}
	paths := backupPaths(prefs.Items)
	managed := filepath.Join(backupRoot, "Instances")
	for _, name := range paths {
		if rel, err := filepath.Rel(filepath.Join(source, name), managed); err == nil && filepath.IsLocal(rel) {
			return false, errors.New("Папка копий находится внутри копируемых файлов")
		}
	}
	if err := os.MkdirAll(managed, 0700); err != nil {
		return false, err
	}
	managed, err = filepath.EvalSymlinks(managed)
	if err != nil {
		return false, err
	}
	for _, name := range paths {
		if rel, err := filepath.Rel(filepath.Join(source, name), managed); err == nil && filepath.IsLocal(rel) {
			return false, errors.New("Папка копий находится внутри копируемых файлов")
		}
	}
	dir := filepath.Join(managed, instanceBackupDirectoryName(source))
	if err := os.Mkdir(dir, 0700); err != nil && !errors.Is(err, fs.ErrExist) {
		return false, err
	}
	if err := verifyWorldBackupDirectory(dir); err != nil {
		return false, err
	}
	copies, err := instanceCopies(dir)
	if err != nil {
		return false, err
	}
	if len(copies) > 0 && interval > 0 {
		last, _ := time.Parse(instanceBackupStamp+".zip", copies[len(copies)-1])
		if !last.After(now) && now.Sub(last) < interval {
			return false, nil
		}
	}
	root, err := os.OpenRoot(source)
	if err != nil {
		return false, err
	}
	defer root.Close()
	tmp, err := os.CreateTemp(dir, ".instance-*.tmp")
	if err != nil {
		return false, err
	}
	defer os.Remove(tmp.Name())
	writer := zip.NewWriter(tmp)
	b := backupContents{ctx: ctx, root: root, zip: writer}
	for _, name := range paths {
		if err = b.include(name, name == "mods", name == "mods" && prefs.ModList); err != nil {
			break
		}
	}
	if err == nil && len(b.mods) != 0 {
		err = b.writeJSON("mod-list.json", b.mods)
	}
	if err == nil && slices.Contains(prefs.Items, "launcher") {
		// Export only game preferences. The account store and local paths are separate.
		err = b.writeJSON("sintet-settings.json", struct {
			MemoryMB, Width, Height int
			AutoMemory, Fullscreen  bool
			JVMProfile              string
			GamePreferences         GamePreferences
		}{settings.MemoryMB, settings.Width, settings.Height, settings.AutoMemory, settings.Fullscreen, settings.JVMProfile, settings.GamePreferences})
		b.count++
	}
	if err == nil && b.count > 0 {
		err = b.writeJSON("sintet-backup.json", struct {
			Profile InstalledProfile `json:"profile"`
			Created time.Time        `json:"created"`
		}{profile, now.UTC()})
	}
	err = errors.Join(err, writer.Close(), tmp.Sync(), tmp.Close(), ctx.Err())
	if err != nil || b.count == 0 {
		return false, err
	}
	final := filepath.Join(dir, now.UTC().Format(instanceBackupStamp+".zip"))
	if err := os.Rename(tmp.Name(), final); err != nil {
		return false, err
	}
	for _, old := range copies[:max(0, len(copies)+1-prefs.Keep)] {
		if err := os.Remove(filepath.Join(dir, old)); err != nil {
			return true, err
		}
	}
	return true, nil
}
