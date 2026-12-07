package plugins

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestLockCache(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "gowall.lock")
	empty, err := ReadLock(path)
	if err != nil || len(empty.Plugins) != 0 {
		t.Fatalf("missing lock = %+v, %v", empty, err)
	}
	body := []byte("template")
	entry := Entry{Source: "https://github.com/o/r/blob/main/dir/a.tmpl", Commit: strings.Repeat("a", 40), SHA256: fmt.Sprintf("%x", sha256.Sum256(body))}
	lock := Lock{Plugins: map[string]Entry{"a": entry}}
	if err := WriteLock(path, lock); err != nil {
		t.Fatal(err)
	}
	got, err := ReadLock(path)
	if err != nil || !reflect.DeepEqual(got, lock) {
		t.Fatalf("ReadLock = %+v, %v", got, err)
	}
	cache := filepath.Join(dir, "plugins", entry.Commit, "dir", "a.tmpl")
	if err := os.MkdirAll(filepath.Dir(cache), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ content, wantErr string }{{"template", ""}, {"corrupt", "gowall plugin fetch"}} {
		if err := os.WriteFile(cache, []byte(tc.content), 0o600); err != nil {
			t.Fatal(err)
		}
		data, err := Cached(dir, entry)
		if tc.wantErr != "" {
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("Cached = %q, %v", data, err)
			}
			continue
		}
		if err != nil || string(data) != tc.content {
			t.Fatalf("Cached = %q, %v", data, err)
		}
		resolved, err := ResolveLink(lock, dir)(entry.Source)
		if err != nil || string(resolved) != tc.content {
			t.Fatalf("ResolveLink = %q, %v", resolved, err)
		}
	}
	if err := os.Remove(cache); err != nil {
		t.Fatal(err)
	}
	if _, err := Cached(dir, entry); err == nil || !strings.Contains(err.Error(), "gowall plugin fetch") {
		t.Fatalf("missing = %v", err)
	}
	if _, err := ResolveLink(lock, dir)("https://github.com/o/r/blob/main/b"); err == nil || !strings.Contains(err.Error(), "gowall plugin add") {
		t.Fatalf("unlocked = %v", err)
	}
}

func TestResolveAmbiguousLink(t *testing.T) {
	source := "https://github.com/o/r/blob/main/base.toml"
	lock := Lock{Plugins: map[string]Entry{
		"a": {Source: source, Commit: strings.Repeat("a", 40), SHA256: strings.Repeat("0", 64)},
		"b": {Source: source, Commit: strings.Repeat("b", 40), SHA256: strings.Repeat("0", 64)},
	}}
	if _, err := ResolveLink(lock, t.TempDir())(source); err == nil || !strings.Contains(err.Error(), "multiple pins") {
		t.Fatalf("ambiguous link = %v", err)
	}
}

func TestCacheSymlink(t *testing.T) {
	dir, configDir := t.TempDir(), t.TempDir()
	body := []byte("[process]\nseed = 1\n")
	entry := Entry{Source: "https://github.com/o/r/blob/main/config.toml", Commit: strings.Repeat("a", 40), SHA256: fmt.Sprintf("%x", sha256.Sum256(body))}
	if err := os.MkdirAll(filepath.Join(dir, "plugins"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(configDir, filepath.Join(dir, "plugins", entry.Commit)); err != nil {
		t.Fatal(err)
	}
	if err := Store(dir, entry, body); err == nil {
		t.Fatal("Store wrote through a symlink")
	}
	if _, err := os.Stat(filepath.Join(configDir, "config.toml")); err == nil {
		t.Fatal("Store wrote outside the cache")
	}
	if err := os.WriteFile(filepath.Join(configDir, "config.toml"), body, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Cached(dir, entry); err == nil {
		t.Fatal("Cached read through a symlink")
	}
}
