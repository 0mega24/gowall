package transaction

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func put(t *testing.T, path, data string, mode os.FileMode) {
	t.Helper()
	if err := os.WriteFile(path, []byte(data), mode); err != nil {
		t.Fatal(err)
	}
}

func contents(t *testing.T, path, want string) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil || string(b) != want {
		t.Fatalf("read %s = %q, %v; want %q", path, b, err, want)
	}
}

func TestApplyRestore(t *testing.T) {
	dir := t.TempDir()
	state := filepath.Join(dir, "state")
	old, same, fresh := filepath.Join(dir, "old"), filepath.Join(dir, "same"), filepath.Join(dir, "nested", "new")
	put(t, old, "old", 0o600)
	put(t, same, "same", 0o640)
	j, err := Apply(state, []Write{{old, []byte("changed"), "a"}, {same, []byte("same"), "b"}, {fresh, []byte("new"), "c"}})
	if err != nil {
		t.Fatal(err)
	}
	if j.Status != "done" || j.Entries[1].Status != "unchanged" {
		t.Fatalf("journal = %+v", j)
	}
	contents(t, old, "changed")
	contents(t, fresh, "new")
	for path, mode := range map[string]os.FileMode{old: 0o600, same: 0o640, fresh: 0o644, filepath.Dir(fresh): 0o755} {
		info, err := os.Stat(path)
		if err != nil || info.Mode().Perm() != mode {
			t.Fatalf("mode %s = %v, %v", path, info, err)
		}
	}
	j, err = Restore(state)
	if err != nil || j.Status != "restored" {
		t.Fatalf("restore = %+v, %v", j, err)
	}
	contents(t, old, "old")
	contents(t, same, "same")
	info, err := os.Stat(old)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("restored mode = %v, %v", info, err)
	}
	if _, err := os.Stat(fresh); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("new target exists: %v", err)
	}
	if _, err := Restore(state); err == nil {
		t.Fatal("second restore succeeded")
	}
}

func TestRestoreConflict(t *testing.T) {
	dir := t.TempDir()
	state := filepath.Join(dir, "state")
	a, b := filepath.Join(dir, "a"), filepath.Join(dir, "b")
	put(t, a, "old", 0o600)
	if _, err := Apply(state, []Write{{a, []byte("new"), "a"}, {b, []byte("new"), "b"}}); err != nil {
		t.Fatal(err)
	}
	put(t, b, "user edit", 0o644)
	_, err := Restore(state)
	if !errors.Is(err, ErrConflict) || !strings.Contains(err.Error(), b) {
		t.Fatalf("conflict = %v", err)
	}
	contents(t, a, "new")
	contents(t, b, "user edit")
}

func TestPartialApply(t *testing.T) {
	dir := t.TempDir()
	state := filepath.Join(dir, "state")
	a := filepath.Join(dir, "a")
	locked := filepath.Join(dir, "locked")
	put(t, a, "old", 0o600)
	if err := os.Mkdir(locked, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chmod(locked, 0o700); err != nil {
			t.Error(err)
		}
	})
	j, err := Apply(state, []Write{{a, []byte("new"), "a"}, {filepath.Join(locked, "b"), []byte("new"), "b"}})
	if !errors.Is(err, ErrPartial) || j.Status != "partial" {
		t.Fatalf("partial = %+v, %v", j, err)
	}
	if _, err := Restore(state); err != nil {
		t.Fatal(err)
	}
	contents(t, a, "old")
	j, err = Apply(state, []Write{{filepath.Join(locked, "b"), []byte("new"), "b"}})
	if err == nil || j.Status != "failed" {
		t.Fatalf("failed = %+v, %v", j, err)
	}
}

func TestInterruptedApply(t *testing.T) {
	dir := t.TempDir()
	state := filepath.Join(dir, "state")
	a, b, c := filepath.Join(dir, "a"), filepath.Join(dir, "b"), filepath.Join(dir, "c")
	put(t, a, "old", 0o600)
	put(t, b, "old", 0o640)
	j, err := Apply(state, []Write{{a, []byte("new"), "a"}, {b, []byte("new"), "b"}, {c, []byte("new"), "c"}})
	if err != nil {
		t.Fatal(err)
	}
	j.Status = "running"
	if err := save(filepath.Join(state, "journal", j.ID), j); err != nil {
		t.Fatal(err)
	}
	put(t, b, "old", 0o640)
	if err := os.Remove(c); err != nil {
		t.Fatal(err)
	}
	if _, err := Apply(state, nil); err == nil || !strings.Contains(err.Error(), "previous apply was interrupted; run gowall restore") {
		t.Fatalf("apply = %v", err)
	}
	if _, err := Restore(state); err != nil {
		t.Fatal(err)
	}
	contents(t, a, "old")
	contents(t, b, "old")
}

func TestRestoreDirectoryConflict(t *testing.T) {
	dir := t.TempDir()
	state := filepath.Join(dir, "state")
	a, b := filepath.Join(dir, "a"), filepath.Join(dir, "b")
	if _, err := Apply(state, []Write{{a, []byte("new"), "a"}, {b, []byte("new"), "b"}}); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(b); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(b, 0o755); err != nil {
		t.Fatal(err)
	}
	_, err := Restore(state)
	if !errors.Is(err, ErrConflict) || !strings.Contains(err.Error(), b) {
		t.Fatalf("directory conflict = %v", err)
	}
	contents(t, a, "new")
	info, err := os.Stat(b)
	if err != nil || !info.IsDir() {
		t.Fatalf("user directory = %v, %v", info, err)
	}
}
