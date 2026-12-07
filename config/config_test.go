package config_test

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/0mega24/golor/v2"
	"github.com/0mega24/golor/v2/convert"

	"github.com/0mega24/gowall/v3/config"
	"github.com/0mega24/gowall/v3/theme"
)

func write(t *testing.T, dir, name, text string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadDefaults(t *testing.T) {
	for _, text := range []string{"", "[process]\ncandidates = 12\n[pairing]\nstrength = 0.0\n"} {
		t.Run(text, func(t *testing.T) {
			f, err := config.Load(write(t, t.TempDir(), "config.toml", text))
			if err != nil {
				t.Fatal(err)
			}
			d := theme.Defaults()
			if text != "" {
				d.Process.Candidates = 12
				d.Pairing.Strength = 0
			}
			if !reflect.DeepEqual(f.Process, config.Process(d.Process)) || !reflect.DeepEqual(f.Pairing, config.Pairing(d.Pairing)) || f.Brights.Lightness != d.Brights.Lightness || f.Context.ForegroundContrast != d.Context.ForegroundContrast || f.Appearance.Mode != "auto" {
				t.Fatalf("Load(%q) = %+v; want defaults with explicit overrides", text, f)
			}
		})
	}
}

func TestLoadStrict(t *testing.T) {
	for _, tc := range []struct{ name, text, want string }{
		{"unknown", "[process]\ncandidatse = 12\n", ":2:"},
		{"nested", "[slots.red.adjust]\nligthness = 0.2\n", ":2:"},
		{"syntax", "[process]\ncandidates = [\n", ":2:"},
		{"color", "[slots.red]\nreference = 'red'\n", "expected #rrggbb"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := write(t, t.TempDir(), "config.toml", tc.text)
			_, err := config.Load(path)
			if err == nil || !strings.Contains(err.Error(), path) || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Load() error = %v; want file and %q", err, tc.want)
			}
		})
	}
}

func TestLoadExtends(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "base.toml", "[slots.red]\nreference = '#c87b7b'\nstrength = 0.8\n[slots.red.adjust]\nchroma = 0.2\n[colors.selection]\nfrom = 'red'\n[colors.selection.adjust]\nhue = 15\n[process]\ncandidates = 17\n")
	write(t, dir, "middle.toml", "extends = 'base.toml'\n[slots.red]\nstrength = 0.0\n[slots.red.adjust]\nlightness = 0.1\n")
	f, err := config.Load(write(t, dir, "child.toml", "extends = 'middle.toml'\n[colors.selection.adjust]\nlightness = 0.3\n"))
	if err != nil {
		t.Fatal(err)
	}
	s := f.Slots["red"]
	c := f.Colors["selection"]
	if s.Reference == nil || s.Reference.Hex() != "#c87b7b" || s.Strength == nil || *s.Strength != 0 || s.Adjust.Chroma != 0.2 || s.Adjust.Lightness != 0.1 || c.From != "red" || c.Adjust.Hue != 15 || c.Adjust.Lightness != 0.3 || f.Process.Candidates != 17 {
		t.Fatalf("Load(child) = %+v, slot %+v, color %+v; want recursive key overlay", f, s, c)
	}
}

func TestLoadExtendsErrors(t *testing.T) {
	for _, tc := range []struct{ name, text, want string }{
		{"link", "extends = 'https://example.org/base.toml'", "extends by link needs plugins (not yet supported)"},
		{"http", "extends = 'http://example.org/base.toml'", "extends by link needs plugins (not yet supported)"},
		{"cycle", "extends = './other.toml'", "cycle"},
		{"base-error", "extends = 'bad.toml'", "bad.toml:2:"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, dir, "other.toml", "extends = 'config.toml'")
			write(t, dir, "bad.toml", "[pairing]\ntone_pul = 0.2\n")
			path := write(t, dir, "config.toml", tc.text)
			_, err := config.Load(path)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Load() error = %v; want %q", err, tc.want)
			}
			if tc.name == "cycle" && (!strings.Contains(err.Error(), "config.toml") || !strings.Contains(err.Error(), "other.toml")) {
				t.Fatalf("cycle error = %v; want both files", err)
			}
		})
	}
}

func validFile(t *testing.T) config.File {
	t.Helper()
	var text strings.Builder
	for i, name := range theme.SlotNames {
		if i >= 8 && i < 16 {
			continue
		}
		text.WriteString("[slots." + name + "]\nreference = '#818283'\n")
	}
	f, err := config.Load(write(t, t.TempDir(), "config.toml", text.String()))
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func TestRecipe(t *testing.T) {
	for _, tc := range []struct {
		name, want string
		change     func(*config.File)
	}{
		{"valid", "", func(f *config.File) {
			f.Slots["bright_red"] = config.SlotSpec{Adjust: config.Tuning{Hue: 5}}
			f.Colors["selection"] = config.ExtraSpec{From: "red"}
		}},
		{"required", "slots.red.reference", func(f *config.File) { delete(f.Slots, "red") }},
		{"invalid", "pairing.strength", func(f *config.File) { f.Pairing.Strength = 2 }},
		{"mode", "appearance.mode", func(f *config.File) { f.Appearance.Mode = "invalid" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := validFile(t)
			tc.change(&f)
			r, err := f.Recipe()
			if tc.want != "" {
				if err == nil || !strings.Contains(err.Error(), tc.want) {
					t.Fatalf("Recipe() error = %v; want %q", err, tc.want)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if r.Slots["red"].Reference.Hex() != "#818283" || r.Slots["bright_red"].Adjust.Hue != 5 || r.Colors["selection"].From != "red" {
				t.Fatalf("Recipe() lost slot or extra fields: %+v", r)
			}
			delete(r.Slots, "red")
			if _, ok := f.Slots["red"]; !ok {
				t.Fatal("Recipe aliases File.Slots")
			}
		})
	}
}

func TestSaveAndEncode(t *testing.T) {
	f := validFile(t)
	f.Extends = "base.toml"
	f.Templates = config.Templates{Enabled: []string{"term"}, Targets: map[string]string{"term": "/tmp/term"}}
	f.Plugins = map[string]config.Plugin{"term": {Source: "https://example.org/term", Target: "/tmp/term", Enabled: true}}
	var out bytes.Buffer
	if err := config.Encode(&out, f); err != nil {
		t.Fatal(err)
	}
	last := -1
	for _, key := range []string{"extends =", "[process]", "[pairing]", "[blanket]", "[brights]", "[context]", "[slots", "[colors", "[templates]", "[plugins", "[appearance]"} {
		pos := strings.Index(out.String(), key)
		if pos <= last {
			t.Fatalf("Encode section %s at %d after %d: %s", key, pos, last, out.String())
		}
		last = pos
	}
	dir := t.TempDir()
	path := write(t, dir, "config.toml", "old bytes\n")
	if err := config.Save(path, f); err != nil {
		t.Fatal(err)
	}
	bak, err := os.ReadFile(path + ".bak")
	if err != nil || string(bak) != "old bytes\n" {
		t.Fatalf("backup = %q, %v", bak, err)
	}
	write(t, dir, "base.toml", "")
	got, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, f) {
		t.Fatalf("Save round trip = %+v; want %+v", got, f)
	}
	if err := config.Save(path, got); err != nil {
		t.Fatal(err)
	}
	again, err := os.ReadFile(path + ".bak")
	var effective bytes.Buffer
	if err := config.Encode(&effective, f); err != nil {
		t.Fatal(err)
	}
	if err != nil || !bytes.Equal(again, effective.Bytes()) {
		t.Fatalf("second backup differs: %s, %v", again, err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 3 {
		t.Fatalf("save left temporary files: %v, %v", entries, err)
	}
	if err := config.Save(filepath.Join(dir, "new.toml"), got); err != nil {
		t.Fatal(err)
	}
}

func TestCapture(t *testing.T) {
	for _, mode := range []theme.Mode{theme.Dark, theme.Light} {
		t.Run(string(mode), func(t *testing.T) {
			f := validFile(t)
			c := theme.Color{R: 4, G: 5, B: 6}
			th := theme.Theme{Dark: theme.Sets{Background: c, Foreground: c}, Light: theme.Sets{Background: theme.Color{R: 250}, Foreground: theme.Color{B: 200}}}
			for i := range th.Dark.ANSI {
				th.Dark.ANSI[i] = theme.Color{R: uint8(i + 10)}
				th.Light.ANSI[i] = theme.Color{B: uint8(i + 20)}
			}
			original := *f.Slots["red"].Reference
			got := config.Capture(f, th, mode)
			set := th.Variant(mode)
			for i, name := range theme.SlotNames {
				if i >= 8 && i < 16 {
					continue
				}
				want := set.Background
				if i < 8 {
					want = set.ANSI[i]
				}
				if name == "foreground" {
					want = set.Foreground
				}
				if got.Slots[name].Reference == nil || *got.Slots[name].Reference != want {
					t.Errorf("Capture(%s).%s = %+v; want %+v", mode, name, got.Slots[name], want)
				}
			}
			if *f.Slots["red"].Reference != original {
				t.Fatal("Capture mutated input")
			}
		})
	}
}

func TestDirs(t *testing.T) {
	for _, tc := range []struct {
		name string
		env  map[string]string
		want [3]string
	}{
		{"fallback", map[string]string{"HOME": "/home/test"}, [3]string{"/home/test/.config/gowall", "/home/test/.cache/gowall", "/home/test/.local/state/gowall"}},
		{"xdg", map[string]string{"HOME": "/home/test", "XDG_CONFIG_HOME": "/config", "XDG_CACHE_HOME": "/cache", "XDG_STATE_HOME": "/state"}, [3]string{"/config/gowall", "/cache/gowall", "/state/gowall"}},
		{"relative", map[string]string{"HOME": "/home/test", "XDG_CONFIG_HOME": "relative"}, [3]string{"/home/test/.config/gowall", "/home/test/.cache/gowall", "/home/test/.local/state/gowall"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, cache, state := config.Dirs(func(k string) string { return tc.env[k] })
			if got := [3]string{c, cache, state}; got != tc.want {
				t.Fatalf("Dirs() = %v; want %v", got, tc.want)
			}
		})
	}
}

func TestExamples(t *testing.T) {
	for _, tc := range []struct{ name, red string }{{"ansi16", "#c87b7b"}, {"xterm", "#cd0000"}} {
		t.Run(tc.name, func(t *testing.T) {
			f, err := config.Load(filepath.Join("..", "examples", "configs", tc.name+".toml"))
			if err != nil {
				t.Fatal(err)
			}
			r, err := f.Recipe()
			if err != nil {
				t.Fatal(err)
			}
			if r.Slots["red"].Reference.Hex() != tc.red || r.Process != theme.Defaults().Process {
				t.Fatalf("example %s = %+v; want %s with defaults", tc.name, r, tc.red)
			}
		})
	}
}

func TestExampleQuality(t *testing.T) {
	landscapes := []struct {
		name  string
		hexes []string
	}{
		{"forest", []string{"#122414", "#24402a", "#315537", "#41653d", "#536b42", "#594c32", "#253c36", "#344c29"}},
		{"lake", []string{"#24486b", "#355c84", "#456e94", "#558c9f", "#427b85", "#465e73", "#242b30", "#687d91"}},
		{"dusk", []string{"#453454", "#655074", "#927790", "#c38c6d", "#b56745", "#874b6e", "#272d42", "#37383b"}},
	}
	for _, name := range []string{"ansi16", "xterm"} {
		t.Run(name, func(t *testing.T) {
			f, err := config.Load(filepath.Join("..", "examples", "configs", name+".toml"))
			if err != nil {
				t.Fatal(err)
			}
			r, err := f.Recipe()
			if err != nil {
				t.Fatal(err)
			}
			for _, landscape := range landscapes {
				t.Run(landscape.name, func(t *testing.T) {
					img := image.NewNRGBA(image.Rect(0, 0, 64, 32))
					for x := range 64 {
						c, err := theme.ParseColor(landscape.hexes[x*len(landscape.hexes)/64])
						if err != nil {
							t.Fatal(err)
						}
						for y := range 32 {
							img.SetNRGBA(x, y, color.NRGBA{R: c.R, G: c.G, B: c.B, A: 255})
						}
					}
					th, err := theme.Generate(context.Background(), img, r)
					if err != nil {
						t.Fatal(err)
					}
					for _, check := range []struct {
						name     string
						color    theme.Color
						min, max float64
					}{
						{"dark bg", th.Dark.Background, 0, 0.30},
						{"dark fg", th.Dark.Foreground, 0.80, 1},
						{"dark white", th.Dark.ANSI[7], 0.65, 1},
						{"light bg", th.Light.Background, 0.85, 1},
						{"light fg", th.Light.Foreground, 0, 0.35},
					} {
						l := convert.ToOKLab(golor.RGB(check.color.R, check.color.G, check.color.B)).L
						if l < check.min || l > check.max {
							t.Errorf("%s L = %.3f; want [%.2f, %.2f]", check.name, l, check.min, check.max)
						}
					}
					for _, i := range []int{1, 2, 3, 4, 5, 6, 9, 10, 11, 12, 13, 14} {
						if th.Light.ANSI[i].Hex() == "#ffffff" {
							t.Errorf("light %s = #ffffff", theme.SlotNames[i])
						}
					}
				})
			}
		})
	}
}
