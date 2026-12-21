// Package engine coordinates generation, template plans and journaled changes.
package engine

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	_ "image/gif"  // Register GIF decoding for Generate.
	_ "image/jpeg" // Register JPEG decoding for Generate.
	_ "image/png"  // Register PNG decoding for Generate.
	"maps"
	"os"
	"path/filepath"
	"slices"
	"time"

	_ "golang.org/x/image/bmp"  // Register BMP decoding for Generate.
	_ "golang.org/x/image/tiff" // Register TIFF decoding for Generate.
	_ "golang.org/x/image/webp" // Register WebP decoding for Generate.

	"github.com/0mega24/gowall/v3/config"
	"github.com/0mega24/gowall/v3/internal/appearance"
	"github.com/0mega24/gowall/v3/internal/plugins"
	"github.com/0mega24/gowall/v3/internal/templates"
	"github.com/0mega24/gowall/v3/internal/transaction"
	"github.com/0mega24/gowall/v3/theme"
)

func (e *Engine) ResolveMode(ctx context.Context, f config.File, override string) (theme.Mode, error) {
	mode := override
	if mode == "" {
		mode = f.Appearance.Mode
	}
	if mode == "auto" {
		ctx, cancel := context.WithTimeout(ctx, time.Second)
		defer cancel()
		scheme, err := e.readScheme(ctx)
		if err == nil && scheme == appearance.Light {
			return theme.Light, nil
		}
		return theme.Dark, nil
	}
	if mode != "dark" && mode != "light" {
		return "", fmt.Errorf("mode: must be dark or light")
	}
	return theme.Mode(mode), nil
}

type Engine struct {
	configPath string
	stateDir   string
	cacheDir   string
	getenv     func(string) string
	readScheme func(context.Context) (appearance.Scheme, error)
}
type Result struct {
	File      config.File
	Theme     theme.Theme
	ImagePath string
}

func New(configPath, stateDir, cacheDir string, getenv func(string) string) *Engine {
	return &Engine{configPath: configPath, stateDir: stateDir, cacheDir: cacheDir, getenv: getenv, readScheme: appearance.Read}
}

func (e *Engine) Plan(res Result, mode theme.Mode) ([]transaction.Write, error) {
	var loaded []templates.Template
	if len(res.File.Templates.Enabled) > 0 {
		var err error
		loaded, err = templates.Load(filepath.Join(filepath.Dir(e.configPath), "templates"))
		if err != nil {
			return nil, err
		}
	}
	byName := make(map[string]templates.Template, len(loaded))
	for _, t := range loaded {
		byName[t.Name] = t
	}
	selected := make([]templates.Template, 0, len(res.File.Templates.Enabled)+len(res.File.Plugins))
	for _, name := range res.File.Templates.Enabled {
		t, ok := byName[name]
		if !ok {
			return nil, fmt.Errorf("enabled template %q is missing", name)
		}
		if target, ok := res.File.Templates.Targets[name]; ok {
			t.Target = target
		}
		selected = append(selected, t)
	}
	var lock plugins.Lock
	for _, name := range slices.Sorted(maps.Keys(res.File.Plugins)) {
		p := res.File.Plugins[name]
		if !p.Enabled {
			continue
		}
		if p.Target == "" {
			return nil, fmt.Errorf("plugin %s has no target; set it in the config", name)
		}
		if lock.Plugins == nil {
			var err error
			lock, err = plugins.ReadLock(filepath.Join(filepath.Dir(e.configPath), "gowall.lock"))
			if err != nil {
				return nil, err
			}
		}
		entry, ok := lock.Plugins[name]
		if !ok || entry.Source != p.Source {
			return nil, fmt.Errorf("unlocked link; run gowall plugin add %s", p.Source)
		}
		body, err := plugins.Cached(e.cacheDir, entry)
		if err != nil {
			return nil, err
		}
		source, err := plugins.ParseLink(entry.Source)
		if err != nil {
			return nil, err
		}
		t, err := templates.Parse(source.Path, body)
		if err != nil {
			return nil, err
		}
		t.Name, t.Target = "plugin:"+name, p.Target
		selected = append(selected, t)
	}

	targets := make(map[string]string, len(selected))
	writes := make([]transaction.Write, 0, len(selected))
	data := templates.Data(res.Theme, mode, filepath.Base(res.ImagePath))
	for _, t := range selected {
		name := t.Name
		target, err := t.ExpandTarget(e.getenv)
		if err != nil {
			return nil, err
		}
		target, err = filepath.Abs(target)
		if err != nil {
			return nil, err
		}
		resolved, err := transaction.Resolve(target)
		if err != nil {
			return nil, err
		}
		if previous, ok := targets[resolved]; ok {
			return nil, fmt.Errorf("duplicate target %s: %s and %s", target, previous, name)
		}
		targets[resolved] = name
		rendered, err := t.Render(data)
		if err != nil {
			return nil, err
		}
		writes = append(writes, transaction.Write{Target: target, Data: rendered, Template: name})
	}
	return writes, nil
}

type Target struct {
	Target   string
	Template string
	Status   string
	Include  string
}
type Report struct {
	Targets     []Target
	Mode        theme.Mode
	Diagnostics []theme.Diagnostic
}

// LoadConfig resolves linked bases through the lock and the verified cache.
func (e *Engine) LoadConfig() (config.File, error) {
	lock, err := plugins.ReadLock(filepath.Join(filepath.Dir(e.configPath), "gowall.lock"))
	if err != nil {
		return config.File{}, err
	}
	f, err := config.LoadWith(e.configPath, plugins.ResolveLink(lock, e.cacheDir))
	if err != nil {
		if _, statErr := os.Stat(e.configPath); errors.Is(statErr, os.ErrNotExist) {
			return config.File{}, fmt.Errorf("no config at %s; run gowall init", e.configPath)
		}
		return config.File{}, err
	}
	return f, nil
}

// SaveConfig writes f over the config file and keeps the values its bases give out of it.
func (e *Engine) SaveConfig(f config.File) error {
	lock, err := plugins.ReadLock(filepath.Join(filepath.Dir(e.configPath), "gowall.lock"))
	if err != nil {
		return err
	}
	return config.SaveOverlay(e.configPath, f, plugins.ResolveLink(lock, e.cacheDir))
}

func DecodeImage(path string) (image.Image, error) {
	file, err := os.Open(path) //nolint:gosec // The caller selects the wallpaper to decode.
	if err != nil {
		return nil, err
	}
	img, _, decodeErr := image.Decode(file)
	if errors.Is(decodeErr, image.ErrFormat) {
		decodeErr = errors.New("unsupported image format (gowall reads JPEG, PNG, GIF, WebP, BMP and TIFF)")
	}
	if err := errors.Join(decodeErr, file.Close()); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return img, nil
}

func (e *Engine) GenerateFrom(ctx context.Context, f config.File, img image.Image, path string) (Result, error) {
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	recipe, err := f.Recipe()
	if err != nil {
		return Result{}, fmt.Errorf("%s: %w", e.configPath, err)
	}
	th, err := theme.Generate(ctx, img, recipe)
	if err != nil {
		return Result{}, err
	}
	return Result{File: f, Theme: th, ImagePath: path}, nil
}

func (e *Engine) Generate(ctx context.Context, imagePath string) (Result, error) {
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	f, err := e.LoadConfig()
	if err != nil {
		return Result{}, err
	}
	img, err := DecodeImage(imagePath)
	if err != nil {
		return Result{}, err
	}
	return e.GenerateFrom(ctx, f, img, imagePath)
}

func (e *Engine) Apply(ctx context.Context, imagePath, override string, dryRun bool) (Report, error) {
	res, err := e.Generate(ctx, imagePath)
	if err != nil {
		return Report{}, err
	}
	mode, err := e.ResolveMode(ctx, res.File, override)
	if err != nil {
		return Report{}, err
	}
	return e.ApplyResult(ctx, res, mode, dryRun)
}

// ApplyResult writes a generated result, so the TUI can apply its in-memory config.
func (e *Engine) ApplyResult(ctx context.Context, res Result, mode theme.Mode, dryRun bool) (Report, error) {
	absolute, err := filepath.Abs(res.ImagePath)
	if err != nil {
		return Report{}, err
	}
	writes, err := e.Plan(res, mode)
	if err != nil {
		return Report{}, err
	}
	report := Report{Mode: mode, Diagnostics: res.Theme.Diagnostics}
	if dryRun {
		for _, w := range writes {
			old, err := os.ReadFile(w.Target)
			if err != nil && !errors.Is(err, os.ErrNotExist) {
				return report, err
			}
			status := "new"
			if err == nil {
				status = "changed"
				if bytes.Equal(old, w.Data) {
					status = "unchanged"
				}
			}
			report.Targets = append(report.Targets, Target{Target: w.Target, Template: w.Template, Status: status})
		}
		return report, nil
	}
	if err := ctx.Err(); err != nil {
		return report, err
	}
	// Resolve include hints before the first write, so a read error cannot follow a successful apply.
	hints := make(map[string]string)
	if len(res.File.Templates.Enabled) > 0 {
		loaded, err := templates.Load(filepath.Join(filepath.Dir(e.configPath), "templates"))
		if err != nil {
			return report, err
		}
		for _, t := range loaded {
			hints[t.Name] = t.Include
		}
	}
	j, err := transaction.Apply(e.stateDir, writes)
	report.Targets = nil
	for _, entry := range j.Entries {
		report.Targets = append(report.Targets, Target{Target: entry.Target, Template: entry.Template, Status: entry.Status})
	}
	if err != nil {
		return report, err
	}
	for i := range report.Targets {
		if report.Targets[i].Status == "new" {
			report.Targets[i].Include = hints[report.Targets[i].Template]
		}
	}
	if err := transaction.SaveLastImage(e.stateDir, absolute); err != nil {
		return report, fmt.Errorf("save last image: %w", err)
	}
	return report, nil
}

func (e *Engine) Restore(ctx context.Context) (Report, error) {
	if err := ctx.Err(); err != nil {
		return Report{}, err
	}
	j, err := transaction.Restore(e.stateDir)
	if err != nil {
		return Report{}, err
	}
	report := Report{}
	for _, entry := range j.Entries {
		if entry.Status == "unchanged" || entry.Status == "skipped" {
			continue
		}
		status := "removed"
		if entry.Existed {
			status = "restored"
		}
		report.Targets = append(report.Targets, Target{Target: entry.Target, Template: entry.Template, Status: status})
	}
	return report, nil
}

type Template struct {
	Name    string
	Target  string
	Enabled bool
	Include string
	Path    string
}

func (e *Engine) ConfigPath() string { return e.configPath }

func (e *Engine) Templates() ([]Template, error) {
	f, err := e.LoadConfig()
	if err != nil {
		return nil, err
	}
	return e.TemplatesOf(f)
}

// TemplatesOf lists the templates in the config folder as config f sets them.
func (e *Engine) TemplatesOf(f config.File) ([]Template, error) {
	loaded, err := templates.Load(filepath.Join(filepath.Dir(e.configPath), "templates"))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	result := make([]Template, 0, len(loaded))
	for _, t := range loaded {
		if target, ok := f.Templates.Targets[t.Name]; ok {
			t.Target = target
		}
		target, err := t.ExpandTarget(e.getenv)
		if err != nil {
			return nil, err
		}
		target, err = filepath.Abs(target)
		if err != nil {
			return nil, err
		}
		result = append(result, Template{Name: t.Name, Target: target, Enabled: slices.Contains(f.Templates.Enabled, t.Name), Include: t.Include, Path: t.Path})
	}
	return result, nil
}

func (e *Engine) Render(ctx context.Context, name, imagePath, override string) ([]byte, []theme.Diagnostic, error) {
	res, err := e.Generate(ctx, imagePath)
	if err != nil {
		return nil, nil, err
	}
	mode, err := e.ResolveMode(ctx, res.File, override)
	if err != nil {
		return nil, nil, err
	}
	loaded, err := templates.Load(filepath.Join(filepath.Dir(e.configPath), "templates"))
	if err != nil {
		return nil, nil, err
	}
	for _, t := range loaded {
		if t.Name == name {
			data, err := t.Render(templates.Data(res.Theme, mode, filepath.Base(imagePath)))
			return data, res.Theme.Diagnostics, err
		}
	}
	return nil, nil, fmt.Errorf("template %q is missing", name)
}
