package plugins

import (
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

// ErrMismatch means the cache differs from the digest in the lock.
var ErrMismatch = errors.New("cache mismatch")

// ErrMissingCache means a locked file must be downloaded with plugin fetch.
var ErrMissingCache = errors.New("cache missing")

type Entry struct {
	Source string `toml:"source"`
	Commit string `toml:"commit"`
	SHA256 string `toml:"sha256"`
}

type Lock struct {
	Plugins map[string]Entry `toml:"plugins"`
}

func validateEntry(e Entry) (Source, error) {
	s, err := ParseLink(e.Source)
	if err != nil {
		return Source{}, err
	}
	if !commitPattern.MatchString(e.Commit) || !hashPattern.MatchString(e.SHA256) {
		return Source{}, fmt.Errorf("invalid lock commit or sha256 for %s", e.Source)
	}
	return s, nil
}

func validateLock(lock Lock) error {
	for name, e := range lock.Plugins {
		if !ValidName(name) {
			return fmt.Errorf("invalid plugin name %q", name)
		}
		if _, err := validateEntry(e); err != nil {
			return err
		}
	}
	return nil
}

func ReadLock(path string) (Lock, error) {
	lock := Lock{Plugins: make(map[string]Entry)}
	data, err := os.ReadFile(path) //nolint:gosec // The caller selects the lock path.
	if errors.Is(err, os.ErrNotExist) {
		return lock, nil
	}
	if err != nil {
		return Lock{}, fmt.Errorf("%s: %w", path, err)
	}
	if err := toml.Unmarshal(data, &lock); err != nil {
		return Lock{}, fmt.Errorf("%s: %w", path, err)
	}
	if err := validateLock(lock); err != nil {
		return Lock{}, fmt.Errorf("%s: %w", path, err)
	}
	return lock, nil
}

func WriteLock(path string, lock Lock) error {
	if err := validateLock(lock); err != nil {
		return err
	}
	data, err := toml.Marshal(lock)
	if err != nil {
		return fmt.Errorf("encode lock: %w", err)
	}
	root, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	return replace(root, filepath.Base(path), data)
}

// replace writes a complete file before it replaces the previous one. The root keeps
// every step, including symlinks inside it, from reaching outside its folder.
func replace(root *os.Root, name string, data []byte) error {
	temp := filepath.Join(filepath.Dir(name), ".gowall-"+rand.Text())
	file, err := root.OpenFile(temp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	defer func() { _ = root.Remove(temp) }()
	if _, err := file.Write(data); err != nil {
		return errors.Join(err, file.Close())
	}
	if err := file.Sync(); err != nil {
		return errors.Join(err, file.Close())
	}
	if err := file.Close(); err != nil {
		return err
	}
	if err := root.Rename(temp, name); err != nil {
		return err
	}
	dir, err := root.Open(filepath.Dir(name))
	if err != nil {
		return err
	}
	return errors.Join(dir.Sync(), dir.Close())
}

// cachePath is relative to <cache>/plugins, which every cache access opens as an os.Root.
func cachePath(e Entry) (string, error) {
	s, err := validateEntry(e)
	if err != nil {
		return "", err
	}
	return filepath.Join(e.Commit, filepath.FromSlash(s.Path)), nil
}

func verify(e Entry, data []byte) error {
	sum := fmt.Sprintf("%x", sha256.Sum256(data))
	if !strings.EqualFold(sum, e.SHA256) {
		return fmt.Errorf("%w for %s; run gowall plugin fetch", ErrMismatch, e.Source)
	}
	return nil
}

func Cached(cacheDir string, e Entry) ([]byte, error) {
	name, err := cachePath(e)
	if err != nil {
		return nil, err
	}
	path := filepath.Join(cacheDir, "plugins", name)
	root, err := os.OpenRoot(filepath.Join(cacheDir, "plugins"))
	var data []byte
	if err == nil {
		data, err = root.ReadFile(name)
		err = errors.Join(err, root.Close())
	}
	if errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("%w %s: %w; run gowall plugin fetch", ErrMissingCache, path, err)
	}
	if err != nil {
		return nil, fmt.Errorf("cache %s: %w; run gowall plugin fetch", path, err)
	}
	if err := verify(e, data); err != nil {
		return nil, err
	}
	return data, nil
}

// Store verifies downloaded content before replacing the cached file.
func Store(cacheDir string, e Entry, data []byte) error {
	name, err := cachePath(e)
	if err != nil {
		return err
	}
	if err := verify(e, data); err != nil {
		return err
	}
	dir := filepath.Join(cacheDir, "plugins")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	if err := root.MkdirAll(filepath.Dir(name), 0o700); err != nil {
		return err
	}
	return replace(root, name, data)
}

func ResolveLink(lock Lock, cacheDir string) func(string) ([]byte, error) {
	return func(link string) ([]byte, error) {
		var entry Entry
		found := false
		for _, e := range lock.Plugins {
			if e.Source != link {
				continue
			}
			if found && e != entry {
				return nil, fmt.Errorf("link %s has multiple pins in gowall.lock; use one pin for config inheritance", link)
			}
			entry, found = e, true
		}
		if !found {
			return nil, fmt.Errorf("unlocked link; run gowall plugin add %s", link)
		}
		return Cached(cacheDir, entry)
	}
}
