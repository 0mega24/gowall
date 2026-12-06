package templates

import (
	"fmt"
	"os"
	"path/filepath"
)

func Load(dirs ...string) ([]Template, error) {
	var result []Template
	paths := make(map[string]string)
	for _, dir := range dirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return nil, fmt.Errorf("templates: read %s: %w", dir, err)
		}
		for _, entry := range entries {
			if entry.IsDir() || filepath.Ext(entry.Name()) != ".tmpl" {
				continue
			}
			path := filepath.Join(dir, entry.Name())
			data, err := os.ReadFile(path) //nolint:gosec // User-selected template files are intentional.
			if err != nil {
				return nil, fmt.Errorf("templates: read %s: %w", path, err)
			}
			t, err := Parse(path, data)
			if err != nil {
				return nil, err
			}
			if previous, ok := paths[t.Name]; ok {
				return nil, fmt.Errorf("duplicate template %q: %s and %s", t.Name, previous, path)
			}
			paths[t.Name] = path
			result = append(result, t)
		}
	}
	return result, nil
}
