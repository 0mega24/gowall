package tui

import (
	"context"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"

	"github.com/0mega24/gowall/v3/config"
	"github.com/0mega24/gowall/v3/engine"
	"github.com/0mega24/gowall/v3/theme"
)

// workshop opens the TUI on a config folder with the alacritty and kitty examples under a
// temporary HOME, so saves and applies stay in the test.
func workshop(t *testing.T) (Model, string) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	dir := filepath.Join(home, ".config", "gowall")
	if err := os.MkdirAll(filepath.Join(dir, "templates"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"alacritty", "kitty"} {
		data, err := os.ReadFile(filepath.Join("../../examples/templates", name+".tmpl"))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "templates", name+".tmpl"), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	f, err := config.Load("../../examples/configs/ansi16.toml")
	if err != nil {
		t.Fatal(err)
	}
	f.Appearance.Mode = "dark"
	f.Templates.Enabled = []string{"alacritty", "kitty"}
	path := filepath.Join(dir, "config.toml")
	if err := config.Save(path, f); err != nil {
		t.Fatal(err)
	}
	base := testModel(t)
	e := engine.New(path, filepath.Join(home, "state"), filepath.Join(home, "cache"), os.Getenv)
	m := New(e, f, base.Image, base.ImagePath, false)
	m.Examples = "../../examples"
	m = send(m, tea.WindowSizeMsg{Width: 80, Height: 24})
	m = send(m, m.Init()())
	return m, path
}

// press sends keys and runs each command they return, as the program would.
func press(m Model, keys ...string) Model {
	for _, k := range keys {
		next, cmd := m.Update(key(k))
		m = next.(Model)
		if cmd != nil {
			if msg, ok := cmd().(generatedMsg); ok {
				m = send(m, msg)
			}
		}
	}
	return m
}

func TestConfigSteps(t *testing.T) {
	for _, tc := range []struct {
		name string
		k    string
		want string
	}{
		{"algorithm", "right", "mediancut"},
		{"algorithm", "left", "octree"},
		{"candidates", "right", "25"},
		{"seed", "left", "0"},
		{"sample_size", "right", "576"},
		{"merge_distance", "left", "0.035"},
		{"strength", "right", "0.55"},
		{"tone_pull", "left", "0.45"},
		{"lightness", "right", "+0.01"},
		{"chroma", "left", "-0.05"},
		{"hue", "right", "5°"},
		{"brights.L", "left", "+0.09"},
		{"brights.C", "right", "+0.05"},
		{"brights.H", "left", "-5°"},
		{"fg contrast", "right", "5"},
		{"ansi contrast", "left", "2.5"},
		{"min_distinct", "right", "0.06"},
		{"mode", "right", "light"},
	} {
		t.Run(tc.name+" "+tc.k, func(t *testing.T) {
			m := testModel(t)
			for fields(&m.File)[m.configRow].name != tc.name {
				m.configRow++
			}
			m = press(m, tc.k)
			if got := fields(&m.File)[m.configRow].value; got != tc.want || !m.dirty {
				t.Fatalf("value = %q, dirty %v; want %q, dirty", got, m.dirty, tc.want)
			}
		})
	}
}

func TestConfigInput(t *testing.T) {
	m := press(testModel(t), "down", "down", "down", "down", "enter", "0", ".", "0", "3", "enter")
	if m.File.Process.MergeDistance != 0.03 || m.inputFor != "" || !m.dirty {
		t.Fatalf("merge_distance = %v, input %q, dirty %v", m.File.Process.MergeDistance, m.inputFor, m.dirty)
	}
	m = press(testModel(t), "down", "down", "down", "down", "enter", "1", "esc")
	if m.File.Process.MergeDistance != 0.04 || m.inputFor != "" || m.dirty {
		t.Fatalf("esc kept the value: %v", m.File.Process.MergeDistance)
	}
	m = press(testModel(t), "down", "down", "down", "down", "enter", "x", "backspace", "y", "enter")
	if m.File.Process.MergeDistance != 0.04 || !strings.Contains(m.status, "not a number") {
		t.Fatalf("bad input: %v, status %q", m.File.Process.MergeDistance, m.status)
	}
	m = press(testModel(t), "down", "down", "down", "down", "down", "down", "enter", "2", "enter")
	if m.File.Pairing.Strength != 0.5 || !strings.Contains(m.status, "pairing.strength") || m.dirty {
		t.Fatalf("invalid strength: %v, status %q", m.File.Pairing.Strength, m.status)
	}
}

func TestAdjustKeys(t *testing.T) {
	m := press(testModel(t), "2", "down")
	out := m.output(1)
	for _, tc := range []struct {
		k     string
		check func(s config.SlotSpec) bool
	}{
		{"l", func(s config.SlotSpec) bool { return s.Adjust.Lightness == -0.01 }},
		{"L", func(s config.SlotSpec) bool { return s.Adjust.Lightness == 0.01 }},
		{"c", func(s config.SlotSpec) bool { return s.Adjust.Chroma == -0.05 }},
		{"C", func(s config.SlotSpec) bool { return s.Adjust.Chroma == 0.05 }},
		{"h", func(s config.SlotSpec) bool { return s.Adjust.Hue == -5 }},
		{"H", func(s config.SlotSpec) bool { return s.Adjust.Hue == 5 }},
		{"s", func(s config.SlotSpec) bool { return s.Strength != nil && *s.Strength == 0.45 }},
		{"S", func(s config.SlotSpec) bool { return s.Strength != nil && *s.Strength == 0.55 }},
		{"p", func(s config.SlotSpec) bool { return s.Pin != nil && *s.Pin == out }},
		{"r", func(s config.SlotSpec) bool { return s.Reference != nil && *s.Reference == out }},
	} {
		t.Run(tc.k, func(t *testing.T) {
			got := press(m, tc.k)
			if !tc.check(got.File.Slots["red"]) || !got.dirty {
				t.Fatalf("red = %+v", got.File.Slots["red"])
			}
			if m.File.Slots["red"] != got.File.Slots["red"] && m.File.Slots["red"].Adjust != (config.Tuning{}) {
				t.Fatal("edit changed the previous model's map")
			}
		})
	}
	reset := press(m, "L", "S", "p", "x")
	if s := reset.File.Slots["red"]; s.Adjust != (config.Tuning{}) || s.Strength != nil || s.Pin != nil || s.Reference == nil {
		t.Fatalf("x left %+v", s)
	}
	if s := press(m, "p", "p").File.Slots["red"]; s.Pin != nil {
		t.Fatal("p did not toggle the pin off")
	}
}

func TestSaveAndQuit(t *testing.T) {
	m, path := workshop(t)
	m = press(m, "down", "down", "down", "down", "left")
	if _, cmd := m.Update(key("q")); cmd != nil {
		t.Fatal("q with unsaved changes quit at once")
	}
	m = press(m, "q")
	if !strings.Contains(m.status, "q again") {
		t.Fatalf("status = %q", m.status)
	}
	if _, cmd := m.Update(key("q")); cmd == nil || cmd() != tea.Quit() {
		t.Fatal("second q did not quit")
	}
	m = press(m, "ctrl+s")
	saved, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Process.MergeDistance != 0.035 || m.dirty || !strings.Contains(m.status, "config.toml.bak") {
		t.Fatalf("saved %v, dirty %v, status %q", saved.Process.MergeDistance, m.dirty, m.status)
	}
	if _, err := os.Stat(path + ".bak"); err != nil {
		t.Fatal(err)
	}
	if _, cmd := m.Update(key("q")); cmd == nil {
		t.Fatal("q after save did not quit")
	}
}

func TestSaveKeepsExtends(t *testing.T) {
	_, path := workshop(t)
	dir := filepath.Dir(path)
	base := filepath.Join(dir, "base.toml")
	if err := os.Rename(path, base); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("extends = \"base.toml\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	e := engine.New(path, filepath.Join(dir, "state"), filepath.Join(dir, "cache"), os.Getenv)
	f, err := e.LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	m := New(e, f, testModel(t).Image, "", false)
	m = send(m, tea.WindowSizeMsg{Width: 80, Height: 24})
	m = send(m, m.Init()())
	if m = press(m, "2", "down", "L", "ctrl+s"); m.dirty {
		t.Fatalf("save failed: %s", m.status)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	saved := string(data)
	if !strings.Contains(saved, "extends = 'base.toml'") || !strings.Contains(saved, "[slots.red.adjust]") ||
		strings.Contains(saved, "merge_distance") || strings.Contains(saved, "[slots.blue") {
		t.Fatalf("saved config:\n%s", saved)
	}
	data, err = os.ReadFile(base)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(base, []byte(strings.Replace(string(data), "merge_distance = 0.04", "merge_distance = 0.02", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	if f, err := config.Load(path); err != nil || f.Process.MergeDistance != 0.02 || f.Slots["red"].Adjust.Lightness != 0.01 {
		t.Fatalf("after base change: %v, %+v", err, f)
	}
}

func TestApplyDialog(t *testing.T) {
	m, _ := workshop(t)
	target := filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "alacritty", "gowall.toml")
	m = press(m, "A")
	if m.dialog == nil || len(m.dialog.Targets) != 2 || m.dialog.Targets[0].Status != "new" {
		t.Fatalf("dialog = %+v, status %q", m.dialog, m.status)
	}
	m = press(m, "esc")
	if _, err := os.Stat(target); m.dialog != nil || err == nil {
		t.Fatal("esc applied or kept the dialog")
	}
	m = press(m, "A", "y")
	data, err := os.ReadFile(target)
	if err != nil || !strings.Contains(string(data), m.Theme.Dark.Background.Hex()) {
		t.Fatalf("target: %v\n%s", err, data)
	}
	if m.dialog != nil || m.status != "applied 2 files · gowall restore undoes" {
		t.Fatalf("status = %q", m.status)
	}
}

// TestApplyDialogCells checks that the dialog changes only its own cells and that its border
// cells keep the frame background: a shaded border cell shows half a cell of shade outside the
// line, which reads as an extra column and row.
func TestApplyDialogCells(t *testing.T) {
	m, _ := workshop(t)
	m = send(m, tea.WindowSizeMsg{Width: 80, Height: 24})
	under := cells(m.View().Content)
	m = press(m, "A")
	over := cells(m.View().Content)
	box := m.applyBox()
	top, bottom := (24-len(box))/2, (24-len(box))/2+len(box)-1
	frameBg := "48;2;29;31;33"
	for y := range over {
		for x := range over[y] {
			inBox := y >= top && y <= bottom && x >= 16 && x < 64
			c := over[y][x]
			switch {
			case !inBox && c != under[y][x]:
				t.Errorf("cell %d,%d outside the box is %+v, want %+v", x, y, c, under[y][x])
			case inBox && (y == top || y == bottom || x == 16 || x == 63) && c.bg != frameBg:
				t.Errorf("border cell %d,%d %q has background %q, want %q", x, y, c.r, c.bg, frameBg)
			case inBox && y > top && y < bottom && x > 16 && x < 63 && c.bg == frameBg:
				t.Errorf("inner cell %d,%d is not shaded", x, y)
			}
		}
	}
}

type cell struct {
	r  rune
	bg string
}

// cells splits a coloured frame into rows of cells with the background each one is drawn on.
func cells(frame string) [][]cell {
	var rows [][]cell
	for line := range strings.SplitSeq(frame, "\n") {
		var row []cell
		bg := ""
		for i := 0; i < len(line); {
			if strings.HasPrefix(line[i:], "\x1b[") {
				end := strings.IndexByte(line[i:], 'm')
				params := line[i+2 : i+end]
				if params == "" {
					bg = ""
				}
				if _, after, ok := strings.Cut(params, "48;2;"); ok {
					bg = "48;2;" + strings.Join(strings.SplitN(after, ";", 4)[:3], ";")
				}
				i += end + 1
				continue
			}
			r, size := utf8.DecodeRuneInString(line[i:])
			row = append(row, cell{r, bg})
			i += size
		}
		rows = append(rows, row)
	}
	return rows
}

func TestTemplateKeys(t *testing.T) {
	m, _ := workshop(t)
	m = press(m, "4")
	if len(m.templates) != 2 || m.templates[0].source != "example" || !strings.Contains(m.templates[0].rendered, m.Theme.Dark.Background.Hex()) {
		t.Fatalf("templates = %+v", m.templates)
	}
	m = press(m, "space")
	if len(m.File.Templates.Enabled) != 1 || m.File.Templates.Enabled[0] != "kitty" || !m.dirty {
		t.Fatalf("enabled = %v", m.File.Templates.Enabled)
	}
	m = press(m, "space", "v")
	if len(m.File.Templates.Enabled) != 2 || m.view != 1 {
		t.Fatalf("enabled = %v, view %d", m.File.Templates.Enabled, m.view)
	}
}

func TestOpenImage(t *testing.T) {
	m, _ := workshop(t)
	img := image.NewNRGBA(image.Rect(0, 0, 8, 8))
	for i := range img.Pix {
		img.Pix[i] = 200
	}
	img.SetNRGBA(0, 0, color.NRGBA{10, 20, 30, 255})
	path := filepath.Join(os.Getenv("HOME"), "lake.png")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(file, img); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	keys := []string{"o"}
	for _, r := range "~/lake.png" {
		keys = append(keys, string(r))
	}
	m = press(m, append(keys, "enter")...)
	if m.ImagePath != path || m.Theme.Dark.Background == (theme.Color{}) {
		t.Fatalf("image = %q, status %q", m.ImagePath, m.status)
	}
	m = press(m, "o", "x", "enter")
	if m.ImagePath != path || m.status == "" {
		t.Fatalf("bad path replaced the image: %q", m.status)
	}
}

// The disk file holds a light apply, so the dark diff changes colour lines.
func diskFromLight(t *testing.T, m Model) {
	t.Helper()
	if _, err := m.engine.ApplyResult(context.Background(), m.result(), theme.Light, false); err != nil {
		t.Fatal(err)
	}
}
