// Package templates loads and renders user-owned theme templates.
package templates

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

type Template struct {
	Name        string
	Description string
	Target      string
	Include     string
	Requires    []string
	Path        string
	body        string
}

func Parse(path string, data []byte) (Template, error) {
	const start = "{{/* gowall\n"
	source := strings.ReplaceAll(string(data), "\r\n", "\n")
	header, ok := strings.CutPrefix(source, start)
	if !ok {
		return Template{}, fmt.Errorf("%s: missing leading gowall header", path)
	}
	header, body, ok := strings.Cut(header, "*/}}")
	if !ok {
		return Template{}, fmt.Errorf("%s: unclosed gowall header", path)
	}
	var meta struct {
		Name        string   `toml:"name"`
		Description string   `toml:"description"`
		Target      string   `toml:"target"`
		Include     string   `toml:"include"`
		Requires    []string `toml:"requires"`
	}
	if err := toml.NewDecoder(strings.NewReader(header)).DisallowUnknownFields().Decode(&meta); err != nil {
		return Template{}, fmt.Errorf("%s: header (invalid TOML or unknown keys): %w", path, err)
	}
	stem := strings.TrimSuffix(filepath.Base(path), ".tmpl")
	if filepath.Ext(path) != ".tmpl" || meta.Name == "" || meta.Name != stem {
		return Template{}, fmt.Errorf("%s: header name %q must match file name %q", path, meta.Name, stem)
	}
	t := Template{Name: meta.Name, Description: meta.Description, Target: meta.Target, Include: meta.Include, Requires: meta.Requires, Path: path, body: strings.TrimPrefix(body, "\n")}
	if _, err := t.ExpandTarget(func(string) string { return "" }); err != nil {
		return Template{}, err
	}
	for _, need := range t.Requires {
		switch need {
		case "ansi", "special", "tones", "candidates":
			continue
		}
		if name, ok := strings.CutPrefix(need, "colors."); !ok || name == "" || strings.Contains(name, ".") {
			return Template{}, fmt.Errorf("%s: unknown requirement %q", path, need)
		}
	}
	return t, nil
}

// ExpandTarget expands only the supported variables through the caller's environment.
// The target is a suggested path; the engine must use the user's configured plugin target.
func (t Template) ExpandTarget(getenv func(string) string) (string, error) {
	var out strings.Builder
	for rest := t.Target; rest != ""; {
		before, after, found := strings.Cut(rest, "$")
		out.WriteString(before)
		if !found {
			break
		}
		var name string
		if strings.HasPrefix(after, "{") {
			var ok bool
			name, rest, ok = strings.Cut(after[1:], "}")
			if !ok {
				return "", fmt.Errorf("%s: malformed target variable", t.Path)
			}
		} else {
			n := 0
			for n < len(after) && (after[n] == '_' || after[n] >= 'A' && after[n] <= 'Z' || after[n] >= 'a' && after[n] <= 'z' || after[n] >= '0' && after[n] <= '9') {
				n++
			}
			name, rest = after[:n], after[n:]
		}
		if name != "HOME" && name != "XDG_CONFIG_HOME" {
			return "", fmt.Errorf("%s: unsupported target variable %q", t.Path, name)
		}
		out.WriteString(getenv(name))
	}
	return out.String(), nil
}
