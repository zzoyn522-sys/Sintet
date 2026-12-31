//go:build linux

package linuxupdate

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
)

const marker = "Sintet user release store v1\n"

var ptrPattern = regexp.MustCompile(`^releases/(?:0|[1-9][0-9]{0,8})\.(?:0|[1-9][0-9]{0,8})\.(?:0|[1-9][0-9]{0,8})-(?:alpha|test)[1-9][0-9]{0,8}-[a-f0-9]{12}$`)

type Store struct{ root, executable string }

func safeDir(p string) bool {
	st, e := os.Lstat(p)
	return e == nil && st.IsDir() && st.Mode().Perm()&0022 == 0
}
func regular(p string) bool {
	st, e := os.Lstat(p)
	return e == nil && st.Mode().IsRegular() && st.Mode().Perm()&0022 == 0
}
func OpenStore(root, executable string) (*Store, error) { return openStore(root, executable, false) }
func OpenRelaunchStore(root, executable string) (*Store, error) {
	return openStore(root, executable, true)
}
func openStore(root, executable string, relaunch bool) (*Store, error) {
	if !filepath.IsAbs(root) || !filepath.IsAbs(executable) || !safeDir(root) || !safeDir(filepath.Join(root, "releases")) || !regular(filepath.Join(root, "owner")) {
		return nil, ErrUnsupported
	}
	st, e := os.Stat(filepath.Join(root, "owner"))
	if e != nil || st.Size() != int64(len(marker)) {
		return nil, ErrUnsupported
	}
	b, e := os.ReadFile(filepath.Join(root, "owner"))
	if e != nil || string(b) != marker {
		return nil, ErrUnsupported
	}
	// Resolve XDG/home symlinks consistently; release pointer is resolved separately.
	root, e = filepath.EvalSymlinks(root)
	if e != nil {
		return nil, ErrUnsupported
	}
	executable, e = filepath.EvalSymlinks(executable)
	if e != nil {
		return nil, ErrUnsupported
	}
	s := &Store{root: root, executable: executable}
	if relaunch {
		_, e = s.RelaunchTarget()
	} else {
		_, e = s.Current()
	}
	if e != nil {
		return nil, e
	}
	return s, nil
}
func (s *Store) pointer(name string) (string, error) {
	p := filepath.Join(s.root, name)
	t, e := os.Readlink(p)
	if os.IsNotExist(e) {
		return "", nil
	}
	if e != nil || !ptrPattern.MatchString(t) || !safeDir(filepath.Join(s.root, t)) {
		return "", errors.New("invalid managed release pointer")
	}
	return t, nil
}
func (s *Store) withLock(f func() error) error {
	// Same owner lock as the Python manager; no stale lock files.
	p := filepath.Join(s.root, "owner")
	if !regular(p) {
		return ErrUnsupported
	}
	fd, e := syscall.Open(p, syscall.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	if e != nil {
		return e
	}
	defer syscall.Close(fd)
	if e = syscall.Flock(fd, syscall.LOCK_EX|syscall.LOCK_NB); e != nil {
		return errors.New("Another Sintet package operation is running")
	}
	defer syscall.Flock(fd, syscall.LOCK_UN)
	return f()
}
func verify(dir string) (string, string, error) {
	entries, e := os.ReadDir(dir)
	if e != nil || len(entries) != len(requiredFiles) {
		return "", "", errors.New("invalid release directory")
	}
	for _, ent := range entries {
		if _, ok := requiredFiles[ent.Name()]; !ok || !regular(filepath.Join(dir, ent.Name())) {
			return "", "", errors.New("invalid release member")
		}
	}
	metadata := func(name string, max int64) ([]byte, error) {
		p := filepath.Join(dir, name)
		f, e := os.Open(p)
		if e != nil {
			return nil, e
		}
		defer f.Close()
		b, e := io.ReadAll(io.LimitReader(f, max+1))
		if e != nil || int64(len(b)) > max {
			return nil, errors.New("oversized release metadata")
		}
		return b, nil
	}
	b, e := metadata("SHA256SUMS", 8192)
	if e != nil {
		return "", "", e
	}
	seen := map[string]bool{}
	var sumSize int64
	for _, line := range strings.Split(strings.TrimSuffix(string(b), "\n"), "\n") {
		if len(line) < 67 || line[64:66] != "  " {
			return "", "", errors.New("invalid SHA256SUMS")
		}
		digest, name := line[:64], line[66:]
		_, ok := requiredFiles[name]
		if !ok || name == "SHA256SUMS" || seen[name] || !digestPattern.MatchString(digest) {
			return "", "", errors.New("invalid checksum manifest")
		}
		seen[name] = true
		f, e := os.Open(filepath.Join(dir, name))
		if e != nil {
			return "", "", e
		}
		h := sha256.New()
		n, e := io.Copy(h, io.LimitReader(f, MaxUnpacked-sumSize+1))
		f.Close()
		sumSize += n
		if e != nil || sumSize > MaxUnpacked || hex.EncodeToString(h.Sum(nil)) != digest {
			return "", "", errors.New("stored release verification failed")
		}
	}
	if len(seen) != len(requiredFiles)-1 {
		return "", "", errors.New("incomplete checksum manifest")
	}
	v, e := metadata("PACKAGE_VERSION", 128)
	if e != nil {
		return "", "", e
	}
	version := strings.TrimSpace(string(v))
	if _, ok := components(version); !ok {
		return "", "", errors.New("invalid package label")
	}
	d := sha256.Sum256(b)
	return version, version + "-" + hex.EncodeToString(d[:])[:12], nil
}
func (s *Store) current() (string, string, error) {
	cur, e := s.pointer("current")
	if e != nil || cur == "" {
		return "", "", ErrUnsupported
	}
	if filepath.Join(s.root, cur, "sintet") != s.executable {
		return "", "", errors.New("Restart the current managed Linux release before updating")
	}
	v, id, e := verify(filepath.Join(s.root, cur))
	if e != nil || cur != "releases/"+id {
		return "", "", errors.New("current managed release verification failed")
	}
	return cur, v, nil
}
func (s *Store) Current() (string, error) { _, v, e := s.current(); return v, e }
func (s *Store) CanRollback() bool {
	cur, currentVersion, e := s.current()
	if e != nil {
		return false
	}
	old, e := s.pointer("previous")
	if e != nil || old == "" || old == cur {
		return false
	}
	previousVersion, id, e := verify(filepath.Join(s.root, old))
	return e == nil && old == "releases/"+id && VersionChannel(previousVersion) == VersionChannel(currentVersion)
}
func (s *Store) swap(name, target string) error {
	temp, e := os.MkdirTemp(s.root, ".link-")
	if e != nil {
		return e
	}
	defer os.RemoveAll(temp)
	link := filepath.Join(temp, "link")
	if e = os.Symlink(target, link); e != nil {
		return e
	}
	return os.Rename(link, filepath.Join(s.root, name))
}
func (s *Store) switchTo(cur, next string) error {
	if cur == next {
		return errors.New("same release")
	}
	old, e := s.pointer("previous")
	if e != nil {
		return e
	}
	if e = s.swap("previous", cur); e != nil {
		return e
	}
	if e = s.swap("current", next); e != nil {
		if old == "" {
			_ = os.Remove(filepath.Join(s.root, "previous"))
		} else {
			_ = s.swap("previous", old)
		}
		return e
	}
	if f, e := os.Open(s.root); e == nil {
		_ = f.Sync()
		f.Close()
	}
	return nil
}
func (s *Store) activate(src io.Reader, want string, switchChannel bool, beforeSwitch func() error) error {
	return s.withLock(func() error {
		cur, v, e := s.current()
		if e != nil {
			return e
		}
		if (!switchChannel && !Newer(want, v)) || (switchChannel && !CanSwitch(want, v)) {
			return errors.New("invalid Linux release update or channel transition")
		}
		dest, e := os.MkdirTemp(filepath.Join(s.root, "releases"), ".stage-")
		if e != nil {
			return e
		}
		defer os.RemoveAll(dest)
		if e = extractArchive(src, dest); e != nil {
			return e
		}
		version, id, e := verify(dest)
		if e != nil {
			return e
		}
		if want != version {
			return errors.New("signed release label differs from package")
		}
		// Keep a revoked/stale TEST package only in the disposable staging dir.
		if beforeSwitch != nil {
			if e := beforeSwitch(); e != nil {
				return e
			}
		}
		next := "releases/" + id
		p := filepath.Join(s.root, next)
		if _, e = os.Lstat(p); e == nil {
			if !safeDir(p) {
				return errors.New("invalid existing release path")
			}
			_, existing, e := verify(p)
			if e != nil || existing != id {
				return errors.New("existing package altered")
			}
			a, e := os.ReadFile(filepath.Join(p, "SHA256SUMS"))
			if e != nil {
				return e
			}
			b, e := os.ReadFile(filepath.Join(dest, "SHA256SUMS"))
			if e != nil || sha256.Sum256(a) != sha256.Sum256(b) {
				return errors.New("existing package differs")
			}
		} else if os.IsNotExist(e) {
			if e = os.Rename(dest, p); e != nil {
				return e
			}
		} else {
			return e
		}
		d, e := os.Open(filepath.Join(s.root, "releases"))
		if e != nil {
			return e
		}
		e = d.Sync()
		d.Close()
		if e != nil {
			return e
		}
		return s.switchTo(cur, next)
	})
}
func (s *Store) Rollback() error {
	return s.withLock(func() error {
		cur, currentVersion, e := s.current()
		if e != nil {
			return e
		}
		old, e := s.pointer("previous")
		if e != nil || old == "" || old == cur {
			return errors.New("no previous managed release")
		}
		previousVersion, id, e := verify(filepath.Join(s.root, old))
		if e != nil || old != "releases/"+id || VersionChannel(previousVersion) != VersionChannel(currentVersion) {
			return errors.New("previous same-channel release verification failed")
		}
		return s.switchTo(cur, old)
	})
}

// RelaunchTarget verifies that the running executable survived as previous and
// target points to a checked managed release; no paths supplied by the UI.
func (s *Store) RelaunchTarget() (string, error) {
	old, e := s.pointer("previous")
	if e != nil || old == "" || filepath.Join(s.root, old, "sintet") != s.executable {
		return "", errors.New("invalid old executable")
	}
	cur, e := s.pointer("current")
	if e != nil || cur == "" || old == cur {
		return "", errors.New("invalid new release")
	}
	_, id, e := verify(filepath.Join(s.root, cur))
	if e != nil || cur != "releases/"+id {
		return "", fmt.Errorf("new managed release verification failed")
	}
	return filepath.Join(s.root, cur, "sintet"), nil
}
