// Package transaction backs up and journals changes to user files.
package transaction

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"
)

var (
	ErrConflict = errors.New("restore conflict")
	ErrPartial  = errors.New("partial apply")
)

type Write struct {
	Target   string
	Data     []byte
	Template string
}
type Entry struct {
	Target   string      `json:"target"`
	Template string      `json:"template"`
	Existed  bool        `json:"existed"`
	Backup   string      `json:"backup,omitempty"`
	SHA256   string      `json:"sha256"`
	Mode     os.FileMode `json:"mode"`
	Status   string      `json:"status"`
}
type Journal struct {
	ID      string  `json:"id"`
	Status  string  `json:"status"`
	Entries []Entry `json:"entries"`
}

func digest(data []byte) string { sum := sha256.Sum256(data); return hex.EncodeToString(sum[:]) }

func replace(path string, data []byte, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil { //nolint:gosec // New target folders use 0755 as specified by the apply contract.
		return err
	}
	temp, err := os.CreateTemp(filepath.Dir(path), ".gowall-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(temp.Name()) }()
	if _, err := temp.Write(data); err != nil {
		return errors.Join(err, temp.Close())
	}
	if err := temp.Chmod(mode); err != nil {
		return errors.Join(err, temp.Close())
	}
	if err := temp.Sync(); err != nil {
		return errors.Join(err, temp.Close())
	}
	if err := temp.Close(); err != nil {
		return err
	}
	if err := os.Rename(temp.Name(), path); err != nil {
		return err
	}
	dir, err := os.Open(filepath.Dir(path))
	if err != nil {
		return err
	}
	return errors.Join(dir.Sync(), dir.Close())
}

func save(dir string, j Journal) error {
	data, err := json.MarshalIndent(j, "", "  ")
	if err != nil {
		return err
	}
	return replace(filepath.Join(dir, "journal.json"), data, 0o600)
}

func journals(stateDir string) ([]Journal, error) {
	dirs, err := os.ReadDir(filepath.Join(stateDir, "journal"))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var result []Journal
	for _, dir := range dirs {
		if !dir.IsDir() {
			continue
		}
		data, err := os.ReadFile(filepath.Join(stateDir, "journal", dir.Name(), "journal.json")) //nolint:gosec // The caller selects the state folder; ReadDir supplies the journal name.
		if err != nil {
			return nil, err
		}
		var j Journal
		if err := json.Unmarshal(data, &j); err != nil {
			return nil, err
		}
		j.ID = dir.Name()
		result = append(result, j)
	}
	slices.Reverse(result)
	return result, nil
}

func Apply(stateDir string, writes []Write) (j Journal, resultErr error) {
	all, err := journals(stateDir)
	if err != nil {
		return j, err
	}
	for _, previous := range all {
		if previous.Status == "running" {
			return j, fmt.Errorf("previous apply was interrupted; run gowall restore")
		}
	}
	j = Journal{ID: time.Now().UTC().Format("20060102T150405.000000000Z"), Status: "running"}
	dir := filepath.Join(stateDir, "journal", j.ID)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return j, err
	}
	if err := save(dir, j); err != nil {
		return j, err
	}
	changed := false
	defer func() {
		if resultErr == nil {
			return
		}
		j.Status = "failed"
		if changed {
			j.Status = "partial"
			resultErr = fmt.Errorf("%w: %w", ErrPartial, resultErr)
		}
		resultErr = errors.Join(resultErr, save(dir, j))
	}()
	for _, w := range writes {
		old, err := os.ReadFile(w.Target)
		existed := err == nil
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return j, err
		}
		entry := Entry{Target: w.Target, Template: w.Template, Existed: existed, SHA256: digest(w.Data), Mode: 0o644, Status: "new"}
		if existed {
			info, err := os.Stat(w.Target)
			if err != nil {
				return j, err
			}
			entry.Mode = info.Mode().Perm()
			entry.Status = "changed"
			if bytes.Equal(old, w.Data) {
				entry.Status = "unchanged"
			} else {
				entry.Backup = fmt.Sprintf("%06d.bak", len(j.Entries))
				if err := replace(filepath.Join(dir, entry.Backup), old, entry.Mode); err != nil {
					return j, err
				}
			}
		}
		j.Entries = append(j.Entries, entry)
		// Persist the intent before rename so restore can recover an interrupted write.
		if err := save(dir, j); err != nil {
			return j, err
		}
		if entry.Status != "unchanged" {
			if err := replace(w.Target, w.Data, entry.Mode); err != nil {
				// Rename can succeed before the parent directory sync reports an error.
				current, readErr := os.ReadFile(w.Target)
				if readErr == nil && bytes.Equal(current, w.Data) {
					changed = true
				}
				return j, err
			}
			changed = true
		}
		if err := save(dir, j); err != nil {
			return j, err
		}
	}
	j.Status = "done"
	return j, save(dir, j)
}

func Restore(stateDir string) (Journal, error) {
	all, err := journals(stateDir)
	if err != nil {
		return Journal{}, err
	}
	for _, j := range all {
		if j.Status == "restored" || j.Status == "failed" {
			continue
		}
		dir := filepath.Join(stateDir, "journal", j.ID)
		skip := make(map[string]bool)
		var conflicts []string
		for _, e := range j.Entries {
			current, err := os.ReadFile(e.Target)
			if err != nil && !errors.Is(err, os.ErrNotExist) {
				conflicts = append(conflicts, e.Target)
				continue
			}
			if err == nil && digest(current) == e.SHA256 {
				continue
			}
			if j.Status == "running" || j.Status == "partial" {
				if !e.Existed && errors.Is(err, os.ErrNotExist) {
					skip[e.Target] = true
					continue
				}
				if e.Existed && e.Backup != "" {
					old, backupErr := os.ReadFile(filepath.Join(dir, e.Backup)) //nolint:gosec // Backup names come from the local apply journal.
					if backupErr != nil {
						return j, backupErr
					}
					if err == nil && bytes.Equal(current, old) {
						skip[e.Target] = true
						continue
					}
				}
			}
			conflicts = append(conflicts, e.Target)
		}
		if len(conflicts) > 0 {
			return j, fmt.Errorf("%w: %v", ErrConflict, conflicts)
		}
		for i, e := range j.Entries {
			if skip[e.Target] {
				j.Entries[i].Status = "skipped"
				continue
			}
			if e.Status == "unchanged" {
				continue
			}
			if e.Existed {
				data, err := os.ReadFile(filepath.Join(dir, e.Backup)) //nolint:gosec // Backup names come from the local apply journal.
				if err != nil {
					return j, err
				}
				if err := replace(e.Target, data, e.Mode); err != nil {
					return j, err
				}
			} else if err := os.Remove(e.Target); err != nil {
				return j, err
			}
		}
		j.Status = "restored"
		return j, save(dir, j)
	}
	return Journal{}, fmt.Errorf("nothing to restore")
}
