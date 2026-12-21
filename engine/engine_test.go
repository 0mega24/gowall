package engine

import (
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/0mega24/gowall/v3/config"
	"github.com/0mega24/gowall/v3/internal/appearance"
	"github.com/0mega24/gowall/v3/theme"
)

func TestResolveMode(t *testing.T) {
	for _, tc := range []struct {
		name, configured, override string
		scheme                     appearance.Scheme
		readErr                    error
		want                       theme.Mode
		bad, read                  bool
	}{
		{name: "override dark", configured: "light", override: "dark", want: theme.Dark},
		{name: "override light", configured: "auto", override: "light", want: theme.Light},
		{name: "config dark", configured: "dark", want: theme.Dark},
		{name: "config light", configured: "light", want: theme.Light},
		{name: "auto dark", configured: "auto", scheme: appearance.Dark, want: theme.Dark, read: true},
		{name: "auto light", configured: "auto", scheme: appearance.Light, want: theme.Light, read: true},
		{name: "auto no preference", configured: "auto", scheme: appearance.NoPreference, want: theme.Dark, read: true},
		{name: "auto error", configured: "auto", scheme: appearance.Light, readErr: errors.New("portal unavailable"), want: theme.Dark, read: true},
		{name: "invalid override", configured: "auto", override: "bad", bad: true},
		{name: "invalid config", configured: "bad", bad: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := New("", "", "", os.Getenv)
			called := false
			parent := context.WithValue(context.Background(), parentKey{}, "parent")
			e.readScheme = func(ctx context.Context) (appearance.Scheme, error) {
				called = true
				deadline, ok := ctx.Deadline()
				if !ok || time.Until(deadline) <= 0 || time.Until(deadline) > time.Second {
					t.Errorf("portal deadline = %v, present %v; want within 1 s", deadline, ok)
				}
				if ctx.Value(parentKey{}) != "parent" {
					t.Error("portal context lost parent value")
				}
				return tc.scheme, tc.readErr
			}
			f := config.File{Appearance: config.Appearance{Mode: tc.configured}}
			got, err := e.ResolveMode(parent, f, tc.override)
			if (err != nil) != tc.bad || got != tc.want {
				t.Fatalf("mode = %q, %v; want %q, bad %v", got, err, tc.want, tc.bad)
			}
			if called != tc.read {
				t.Errorf("portal called = %v, want %v", called, tc.read)
			}
		})
	}
}

func TestPlan(t *testing.T) {
	dir := t.TempDir()
	templatesDir := filepath.Join(dir, "templates")
	if err := os.Mkdir(templatesDir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"a", "b"} {
		source := fmt.Sprintf("{{/* gowall\nname = %q\ntarget = \"$HOME/%s\"\n*/}}\n{{.mode}} {{.image}}", name, name)
		if err := os.WriteFile(filepath.Join(templatesDir, name+".tmpl"), []byte(source), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, "real"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("real", filepath.Join(dir, "alias")); err != nil {
		t.Fatal(err)
	}
	e := New(filepath.Join(dir, "config.toml"), filepath.Join(dir, "state"), filepath.Join(dir, "cache"), func(string) string { return dir })
	for _, tc := range []struct {
		name    string
		enabled []string
		targets map[string]string
		wantErr string
	}{
		{"order", []string{"b", "a"}, map[string]string{"b": "$HOME/override"}, ""},
		{"duplicate", []string{"a", "b"}, map[string]string{"b": "$HOME/a"}, "duplicate target"},
		{"symlink duplicate", []string{"a", "b"}, map[string]string{"a": "$HOME/real/theme", "b": "$HOME/alias/theme"}, "duplicate target"},
		{"missing", []string{"missing"}, nil, "missing"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			writes, err := e.Plan(Result{File: config.File{Templates: config.Templates{Enabled: tc.enabled, Targets: tc.targets}}, ImagePath: "/pictures/forest.png"}, theme.Light)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("Plan = %v; want %s", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if len(writes) != 2 || writes[0].Template != "b" || writes[0].Target != filepath.Join(dir, "override") || writes[1].Template != "a" || string(writes[0].Data) != "light forest.png" {
				t.Fatalf("writes = %+v", writes)
			}
		})
	}
}

func TestGenerateApplyRestore(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config.toml")
	target := filepath.Join(dir, "output")
	f, err := config.Load("../examples/configs/ansi16.toml")
	if err != nil {
		t.Fatal(err)
	}
	f.Templates.Enabled = []string{"a"}
	if err := config.Save(configPath, f); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "templates"), 0o755); err != nil {
		t.Fatal(err)
	}
	source := fmt.Sprintf("{{/* gowall\nname = 'a'\ntarget = %q\n*/}}\n{{.mode}} {{.image}}", target)
	if err := os.WriteFile(filepath.Join(dir, "templates", "a.tmpl"), []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	state := filepath.Join(dir, "state")
	e := New(configPath, state, filepath.Join(dir, "cache"), func(string) string { return dir })
	ctx := context.Background()
	wallpaper := filepath.Join(dir, "forest.png")
	if err := writeWallpaper(wallpaper); err != nil {
		t.Fatal(err)
	}
	res, err := e.Generate(ctx, wallpaper)
	if err != nil {
		t.Fatal(err)
	}
	if res.ImagePath != wallpaper || len(res.Theme.Trace) < 18 {
		t.Fatalf("result = %+v", res)
	}
	report, err := e.Apply(ctx, wallpaper, "light", true)
	if err != nil {
		t.Fatal(err)
	}
	if report.Mode != theme.Light || len(report.Targets) != 1 || report.Targets[0].Status != "new" {
		t.Fatalf("report = %+v", report)
	}
	if _, err := os.Stat(target); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("dry run target: %v", err)
	}
	if _, err := os.Stat(state); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("dry run state: %v", err)
	}
	for _, status := range []string{"new", "unchanged", "changed"} {
		if status == "changed" {
			if err := os.WriteFile(target, []byte("old"), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		report, err = e.Apply(ctx, wallpaper, "dark", false)
		if err != nil || report.Targets[0].Status != status {
			t.Fatalf("apply = %+v, %v; want %s", report, err, status)
		}
	}
	report, err = e.Restore(ctx)
	if err != nil || report.Targets[0].Status != "restored" {
		t.Fatalf("restore = %+v, %v", report, err)
	}
	b, err := os.ReadFile(target)
	if err != nil || string(b) != "old" {
		t.Fatalf("restored = %q, %v", b, err)
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := e.Restore(canceled); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled restore = %v", err)
	}
}

// writeWallpaper writes a small striped PNG, so the test needs no files outside the package
// (the Nix build copies only the Go sources).
func writeWallpaper(path string) error {
	stripes := []color.NRGBA{
		{0x2d, 0x5a, 0x2e, 255},
		{0x6e, 0x4e, 0x2e, 255},
		{0x1f, 0x6f, 0x8b, 255},
		{0xdf, 0x6d, 0x35, 255},
		{0x9c, 0x39, 0x34, 255},
		{0xc9, 0xee, 0xf0, 255},
		{0x26, 0x10, 0x24, 255},
		{0xb8, 0x86, 0x2e, 255},
	}
	img := image.NewNRGBA(image.Rect(0, 0, 64, 32))
	for y := range 32 {
		for x := range 64 {
			img.SetNRGBA(x, y, stripes[x*len(stripes)/64])
		}
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	return errors.Join(png.Encode(f, img), f.Close())
}

type parentKey struct{} // context key for TestResolveMode
func TestGenerateFrom(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	f, err := config.Load("../examples/configs/ansi16.toml")
	if err != nil {
		t.Fatal(err)
	}
	if err := config.Save(path, f); err != nil {
		t.Fatal(err)
	}
	wallpaper := filepath.Join(dir, "forest.png")
	if err := writeWallpaper(wallpaper); err != nil {
		t.Fatal(err)
	}
	e := New(path, filepath.Join(dir, "state"), filepath.Join(dir, "cache"), os.Getenv)
	loaded, err := e.LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	img, err := DecodeImage(wallpaper)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(wallpaper); err != nil {
		t.Fatal(err)
	}
	result, err := e.GenerateFrom(context.Background(), loaded, img, wallpaper)
	if err != nil {
		t.Fatal(err)
	}
	if result.ImagePath != wallpaper || len(result.Theme.Trace) < 18 {
		t.Fatalf("GenerateFrom = %+v", result)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := e.GenerateFrom(ctx, loaded, img, wallpaper); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled GenerateFrom = %v", err)
	}
}

func TestApplyLastImage(t *testing.T) {
	dir := t.TempDir()
	f, err := config.Load("../examples/configs/ansi16.toml")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "config.toml")
	if err := config.Save(path, f); err != nil {
		t.Fatal(err)
	}
	wallpaper := filepath.Join(dir, "forest.png")
	if err := writeWallpaper(wallpaper); err != nil {
		t.Fatal(err)
	}
	state := filepath.Join(dir, "state")
	e := New(path, state, filepath.Join(filepath.Dir(state), "cache"), os.Getenv)
	last := filepath.Join(state, "last-image")
	if _, err := e.Apply(context.Background(), wallpaper, "", true); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(last); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("dry run last image: %v", err)
	}
	if _, err := e.Apply(context.Background(), wallpaper, "", false); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(last)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != wallpaper+"\n" {
		t.Fatalf("last-image = %q, want %q", got, wallpaper+"\n")
	}
	if _, err := e.Apply(context.Background(), "missing.png", "", false); err == nil {
		t.Fatal("missing wallpaper accepted")
	}
	got, err = os.ReadFile(last)
	if err != nil || string(got) != wallpaper+"\n" {
		t.Fatalf("failed apply changed last-image: %q, %v", got, err)
	}
}

func TestDecodeImageFormats(t *testing.T) {
	for _, name := range []string{"forest.webp", "lossless.webp", "forest.bmp", "forest.tiff", "webp-named.jpg"} {
		t.Run(name, func(t *testing.T) {
			img, err := DecodeImage(filepath.Join("testdata", name))
			if err != nil || img.Bounds().Dx() != 16 {
				t.Fatalf("DecodeImage = %v, %v", img, err)
			}
		})
	}
	bad := filepath.Join(t.TempDir(), "art.avif")
	if err := os.WriteFile(bad, []byte("not an image"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := DecodeImage(bad); err == nil || !strings.Contains(err.Error(), "unsupported image format") {
		t.Fatalf("DecodeImage(unknown) = %v", err)
	}
}
