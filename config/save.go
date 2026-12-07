package config

import (
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"

	"github.com/pelletier/go-toml/v2"
)

// Encode writes sections in the stage order defined in DESIGN.md.
func Encode(w io.Writer, f File) error {
	if err := toml.NewEncoder(w).Encode(f); err != nil {
		return fmt.Errorf("encode config: %w", err)
	}
	return nil
}

func Save(path string, f File) error {
	// Encode before touching either the config or its previous backup.
	data, err := toml.Marshal(f)
	if err != nil {
		return fmt.Errorf("%s: encode: %w", path, err)
	}
	return save(path, data)
}

// EditPlugins changes the [plugins] table of one config file and keeps its other keys as
// written, so values from its bases are not copied into it.
func EditPlugins(path string, edit func(map[string]Plugin)) error {
	data, err := os.ReadFile(path) //nolint:gosec // The caller selects the config file to edit.
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	var tables map[string]any
	if err := toml.Unmarshal(data, &tables); err != nil {
		return decodeError(path, err)
	}
	var f File
	if err := toml.Unmarshal(data, &f); err != nil {
		return decodeError(path, err)
	}
	if f.Plugins == nil {
		f.Plugins = make(map[string]Plugin)
	}
	before := maps.Clone(f.Plugins)
	edit(f.Plugins)
	if maps.Equal(before, f.Plugins) {
		return nil
	}
	tables["plugins"] = f.Plugins
	data, err = toml.Marshal(tables)
	if err != nil {
		return fmt.Errorf("%s: encode: %w", path, err)
	}
	return save(path, data)
}

// save keeps the previous file as path.bak.
func save(path string, data []byte) error {
	old, err := os.ReadFile(path) //nolint:gosec // The caller selects the config file to back up.
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("%s: %w", path, err)
	}
	if err == nil {
		if err := replace(path+".bak", old); err != nil {
			return err
		}
	}
	return replace(path, data)
}

func replace(path string, data []byte) error {
	temp, err := os.CreateTemp(filepath.Dir(path), ".gowall-*")
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	// Remove our temporary file on every error path; after rename it no longer exists.
	defer func() { _ = os.Remove(temp.Name()) }()
	if _, err := temp.Write(data); err != nil {
		return errors.Join(fmt.Errorf("%s: %w", path, err), temp.Close())
	}
	if err := temp.Sync(); err != nil {
		return errors.Join(fmt.Errorf("%s: %w", path, err), temp.Close())
	}
	if err := temp.Close(); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	if err := os.Rename(temp.Name(), path); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	dir, err := os.Open(filepath.Dir(path))
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return errors.Join(dir.Sync(), dir.Close())
}
