// Package config reads and saves gowall configuration files.
package config

import (
	"bytes"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/pelletier/go-toml/v2"

	"github.com/0mega24/gowall/v3/theme"
)

type Process struct {
	Algorithm     string  `toml:"algorithm"`
	Candidates    int     `toml:"candidates"`
	Seed          int64   `toml:"seed"`
	MaxIterations int     `toml:"max_iterations"`
	SampleSize    int     `toml:"sample_size"`
	MergeDistance float64 `toml:"merge_distance"`
}

type Pairing struct {
	Strength float64 `toml:"strength"`
	TonePull float64 `toml:"tone_pull"`
}

type Tuning struct {
	Lightness float64 `toml:"lightness"`
	Chroma    float64 `toml:"chroma"`
	Hue       float64 `toml:"hue"`
}

type Context struct {
	ForegroundContrast float64 `toml:"foreground_contrast"`
	ANSIContrast       float64 `toml:"ansi_contrast"`
	MinDistinct        float64 `toml:"min_distinct"`
}

type SlotSpec struct {
	Reference     *theme.Color `toml:"reference,omitempty"`
	Strength      *float64     `toml:"strength,omitempty"`
	Adjust        Tuning       `toml:"adjust"`
	LockLightness *float64     `toml:"lock_lightness,omitempty"`
	LockChroma    *float64     `toml:"lock_chroma,omitempty"`
	LockHue       *float64     `toml:"lock_hue,omitempty"`
	Pin           *theme.Color `toml:"pin,omitempty"`
}

type ExtraSpec struct {
	From      string       `toml:"from,omitempty"`
	Reference *theme.Color `toml:"reference,omitempty"`
	Strength  *float64     `toml:"strength,omitempty"`
	Adjust    Tuning       `toml:"adjust"`
	Pin       *theme.Color `toml:"pin,omitempty"`
}

type Templates struct {
	Enabled []string          `toml:"enabled"`
	Targets map[string]string `toml:"targets"`
}

type Plugin struct {
	Source  string `toml:"source"`
	Target  string `toml:"target"`
	Enabled bool   `toml:"enabled"`
}

type Appearance struct {
	Mode string `toml:"mode"`
}

type File struct {
	Extends    string               `toml:"extends,omitempty"`
	Process    Process              `toml:"process"`
	Pairing    Pairing              `toml:"pairing"`
	Blanket    Tuning               `toml:"blanket"`
	Brights    Tuning               `toml:"brights"`
	Context    Context              `toml:"context"`
	Slots      map[string]SlotSpec  `toml:"slots"`
	Colors     map[string]ExtraSpec `toml:"colors"`
	Templates  Templates            `toml:"templates"`
	Plugins    map[string]Plugin    `toml:"plugins"`
	Appearance Appearance           `toml:"appearance"`
}

func defaults() File {
	d := theme.Defaults()
	return File{
		Process: Process(d.Process), Pairing: Pairing(d.Pairing), Blanket: Tuning(d.Blanket),
		Brights: Tuning(d.Brights), Context: Context(d.Context),
		Slots: make(map[string]SlotSpec), Colors: make(map[string]ExtraSpec),
		Templates: Templates{Enabled: []string{}, Targets: make(map[string]string)},
		Plugins:   make(map[string]Plugin), Appearance: Appearance{Mode: "auto"},
	}
}

func Load(path string) (File, error) {
	return LoadWith(path, nil)
}

// LoadWith resolves linked base configs through the caller's verified plugin cache.
func LoadWith(path string, resolve func(link string) ([]byte, error)) (File, error) {
	tables, err := loadFile(path, nil, resolve)
	if err != nil {
		return File{}, err
	}
	data, err := toml.Marshal(tables)
	if err != nil {
		return File{}, fmt.Errorf("%s: %w", path, err)
	}
	f := defaults()
	if err := toml.Unmarshal(data, &f); err != nil {
		return File{}, decodeError(path, err)
	}
	return f, nil
}

// loadFile reads one of the user's own config files.
func loadFile(path string, chain []string, resolve func(string) ([]byte, error)) (map[string]any, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	canonical, err := filepath.EvalSymlinks(absolute)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	data, err := os.ReadFile(path) //nolint:gosec // Config paths and local extends paths are selected by the caller.
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return loadTables(path, data, filepath.Dir(path), canonical, chain, resolve)
}

// loadTables merges one source over its bases. A linked source has no dir.
func loadTables(name string, data []byte, dir, id string, chain []string, resolve func(string) ([]byte, error)) (map[string]any, error) {
	if slices.Contains(chain, id) {
		return nil, fmt.Errorf("extends cycle: %s", strings.Join(append(chain, id), " -> "))
	}
	chain = append(chain, id)
	// Check each source before merging, so errors keep their original file and line.
	f := defaults()
	if err := toml.NewDecoder(bytes.NewReader(data)).DisallowUnknownFields().Decode(&f); err != nil {
		return nil, decodeError(name, err)
	}
	var child map[string]any
	if err := toml.Unmarshal(data, &child); err != nil {
		return nil, decodeError(name, err)
	}
	linkedBase := strings.HasPrefix(strings.ToLower(f.Extends), "https://")
	// Empty tables set nothing, so the example configs stay valid bases.
	hasTemplates := len(f.Templates.Enabled)+len(f.Templates.Targets) > 0
	hasPlugins := len(f.Plugins) > 0
	// Targets and local files stay under the user's control: a link can only set colours.
	if dir == "" && (hasTemplates || hasPlugins || f.Extends != "" && !linkedBase) {
		return nil, fmt.Errorf("%s: a linked config may not set templates, plugins or local extends", name)
	}
	// plugin remove edits the root, so it must hold every entry.
	if len(chain) > 1 && hasPlugins {
		return nil, fmt.Errorf("%s: [plugins] is allowed only in the root config", name)
	}
	if f.Extends == "" {
		return child, nil
	}
	base, err := loadBase(name, f.Extends, dir, chain, resolve)
	if err != nil {
		return nil, err
	}
	overlay(base, child)
	return base, nil
}

// loadBase loads the chain that name extends; dir is the folder of name.
func loadBase(name, extends, dir string, chain []string, resolve func(string) ([]byte, error)) (map[string]any, error) {
	switch {
	case strings.HasPrefix(strings.ToLower(extends), "https://"):
		if resolve == nil {
			return nil, fmt.Errorf("%s: extends by link needs plugins (not yet supported)", name)
		}
		linked, err := resolve(extends)
		if err != nil {
			return nil, fmt.Errorf("%s: extends: %w", name, err)
		}
		return loadTables(extends, linked, "", extends, chain, resolve)
	case strings.HasPrefix(strings.ToLower(extends), "http://"):
		return nil, fmt.Errorf("%s: extends by link needs plugins (not yet supported)", name)
	case filepath.IsAbs(extends):
		return loadFile(extends, chain, resolve)
	default:
		return loadFile(filepath.Join(dir, extends), chain, resolve)
	}
}

func overlay(base, child map[string]any) {
	for key, value := range child {
		table, isTable := value.(map[string]any)
		old, oldIsTable := base[key].(map[string]any)
		if isTable && oldIsTable {
			overlay(old, table)
			continue
		}
		base[key] = value
	}
}

func decodeError(path string, err error) error {
	var strict *toml.StrictMissingError
	if errors.As(err, &strict) && len(strict.Errors) > 0 {
		row, col := strict.Errors[0].Position()
		return fmt.Errorf("%s:%d:%d: unknown key %s: %w", path, row, col, strings.Join(strict.Errors[0].Key(), "."), err)
	}
	if de, ok := errors.AsType[*toml.DecodeError](err); ok {
		row, col := de.Position()
		return fmt.Errorf("%s:%d:%d: %w", path, row, col, err)
	}
	return fmt.Errorf("%s: %w", path, err)
}

func (f File) Recipe() (theme.Recipe, error) {
	if !slices.Contains([]string{"auto", "dark", "light"}, f.Appearance.Mode) {
		return theme.Recipe{}, fmt.Errorf("appearance.mode: must be auto, dark or light")
	}
	r := theme.Recipe{
		Process: theme.Process(f.Process), Pairing: theme.Pairing(f.Pairing),
		Blanket: theme.Tuning(f.Blanket), Brights: theme.Tuning(f.Brights), Context: theme.Context(f.Context),
		Slots: make(map[string]theme.SlotSpec, len(f.Slots)), Colors: make(map[string]theme.ExtraSpec, len(f.Colors)),
	}
	for name, s := range f.Slots {
		r.Slots[name] = theme.SlotSpec{Reference: s.Reference, Strength: s.Strength, Adjust: theme.Tuning(s.Adjust), LockLightness: s.LockLightness, LockChroma: s.LockChroma, LockHue: s.LockHue, Pin: s.Pin}
	}
	for name, c := range f.Colors {
		r.Colors[name] = theme.ExtraSpec{From: c.From, Reference: c.Reference, Strength: c.Strength, Adjust: theme.Tuning(c.Adjust), Pin: c.Pin}
	}
	if err := r.Validate(); err != nil {
		return theme.Recipe{}, err
	}
	return r, nil
}

// Capture uses the generated normal, background and foreground colours as references.
func Capture(f File, th theme.Theme, mode theme.Mode) File {
	f.Slots = maps.Clone(f.Slots)
	if f.Slots == nil {
		f.Slots = make(map[string]SlotSpec)
	}
	set := th.Variant(mode)
	for i, name := range theme.SlotNames {
		if i >= 8 && i < 16 {
			continue
		}
		color := set.Background
		if i < 8 {
			color = set.ANSI[i]
		}
		if name == "foreground" {
			color = set.Foreground
		}
		slot := f.Slots[name]
		slot.Reference = &color
		f.Slots[name] = slot
	}
	return f
}
