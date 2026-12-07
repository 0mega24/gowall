package transaction

import (
	"errors"
	"fmt"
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

func TestApplySyncsJournalParents(t *testing.T) {
	dir := t.TempDir()
	state := filepath.Join(dir, "state")
	target := filepath.Join(dir, "theme")
	put(t, target, "old", 0o600)
	var synced []string
	stop := errors.New("sync failed")
	_, err := apply(state, []Write{{target, []byte("new"), "a"}}, func(path string) error {
		contents(t, target, "old")
		synced = append(synced, path)
		if path == filepath.Join(state, "journal") {
			return stop
		}
		return syncDir(path)
	})
	if !errors.Is(err, stop) {
		t.Fatalf("apply = %v; want sync failure", err)
	}
	want := []string{dir, state, filepath.Join(state, "journal")}
	if strings.Join(synced, "|") != strings.Join(want, "|") {
		t.Fatalf("synced = %v; want %v", synced, want)
	}
	contents(t, target, "old")
}

func TestApplyRestoreSymlink(t *testing.T) {
	for _, existing := range []bool{true, false} {
		t.Run(fmt.Sprint(existing), func(t *testing.T) {
			dir := t.TempDir()
			state := filepath.Join(dir, "state")
			referent := filepath.Join(dir, "dotfiles", "theme")
			if err := os.Mkdir(filepath.Dir(referent), 0o755); err != nil {
				t.Fatal(err)
			}
			if existing {
				put(t, referent, "old", 0o600)
			}
			link := filepath.Join(dir, "theme")
			if err := os.Symlink("dotfiles/theme", link); err != nil {
				t.Fatal(err)
			}
			j, err := Apply(state, []Write{{link, []byte("new"), "a"}})
			if err != nil {
				t.Fatal(err)
			}
			if j.Entries[0].Target != link {
				t.Fatalf("reported target = %s; want %s", j.Entries[0].Target, link)
			}
			if target, err := os.Readlink(link); err != nil || target != "dotfiles/theme" {
				t.Fatalf("link = %q, %v", target, err)
			}
			contents(t, referent, "new")
			wantLink := "dotfiles/theme"
			if !existing {
				// Restore uses the journaled referent even if the link changes.
				if err := os.Remove(link); err != nil {
					t.Fatal(err)
				}
				wantLink = "elsewhere"
				if err := os.Symlink(wantLink, link); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := Restore(state); err != nil {
				t.Fatal(err)
			}
			if target, err := os.Readlink(link); err != nil || target != wantLink {
				t.Fatalf("restored link = %q, %v", target, err)
			}
			if existing {
				contents(t, referent, "old")
			} else if _, err := os.Stat(referent); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("new referent still exists: %v", err)
			}
		})
	}
}

func TestResumeRestore(t *testing.T) {
	dir := t.TempDir()
	state := filepath.Join(dir, "state")
	a, b, fresh := filepath.Join(dir, "a"), filepath.Join(dir, "b"), filepath.Join(dir, "fresh")
	put(t, a, "old a", 0o600)
	put(t, b, "old b", 0o600)
	if _, err := Apply(state, []Write{{a, []byte("new"), "a"}, {b, []byte("new"), "b"}, {fresh, []byte("new"), "c"}}); err != nil {
		t.Fatal(err)
	}
	put(t, a, "old a", 0o600)
	if err := os.Remove(fresh); err != nil {
		t.Fatal(err)
	}
	j, err := Restore(state)
	if err != nil || j.Status != "restored" {
		t.Fatalf("Restore = %+v, %v", j, err)
	}
	contents(t, a, "old a")
	contents(t, b, "old b")
	if j.Entries[0].Status != "skipped" || j.Entries[2].Status != "skipped" {
		t.Fatalf("already restored entries = %+v", j.Entries)
	}
}

func TestJournalsSkipMissingJSON(t *testing.T) {
	state := t.TempDir()
	j, err := Apply(state, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(state, "journal", "incomplete"), 0o700); err != nil {
		t.Fatal(err)
	}
	all, err := journals(state)
	if err != nil || len(all) != 1 || all[0].ID != j.ID {
		t.Fatalf("journals = %+v, %v; want %s", all, err, j.ID)
	}
}

func TestRestoreSyncsRemoval(t *testing.T) {
	dir := t.TempDir()
	state := filepath.Join(dir, "state")
	target := filepath.Join(dir, "new")
	if _, err := Apply(state, []Write{{target, []byte("new"), "a"}}); err != nil {
		t.Fatal(err)
	}
	var synced []string
	stop := errors.New("sync failed")
	j, err := restore(state, func(path string) error {
		if _, err := os.Stat(target); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("target must be removed before sync: %v", err)
		}
		synced = append(synced, path)
		return stop
	})
	if !errors.Is(err, stop) || len(synced) != 1 || synced[0] != dir {
		t.Fatalf("restore syncs = %v, %v; want [%s], sync failure", synced, err, dir)
	}
	if j.Status == "restored" {
		t.Fatal("restore marked complete despite failed sync")
	}
}

func TestApplyRestoreSpecialMode(t *testing.T) {
	dir := t.TempDir()
	state := filepath.Join(dir, "state")
	target := filepath.Join(dir, "theme")
	put(t, target, "old", 0o600)
	// Unix 02640: Go represents setgid with ModeSetgid, not the Unix bit.
	want := os.FileMode(0o640) | os.ModeSetgid
	if err := os.Chmod(target, want); errors.Is(err, os.ErrPermission) {
		t.Skip("this filesystem refuses setgid files (the Nix build sandbox does)")
	} else if err != nil {
		t.Fatal(err)
	}
	checkMode := func(path string) {
		t.Helper()
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if got := info.Mode() & (os.ModePerm | os.ModeSetuid | os.ModeSetgid | os.ModeSticky); got != want {
			t.Fatalf("mode %s = %v; want %v (02640)", path, got, want)
		}
	}
	checkMode(target)
	j, err := Apply(state, []Write{{target, []byte("new"), "a"}})
	if err != nil {
		t.Fatal(err)
	}
	checkMode(target)
	checkMode(filepath.Join(state, "journal", j.ID, j.Entries[0].Backup))
	if _, err := Restore(state); err != nil {
		t.Fatal(err)
	}
	checkMode(target)
	contents(t, target, "old")
}
