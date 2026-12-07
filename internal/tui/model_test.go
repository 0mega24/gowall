package tui

import (
	"context"
	"flag"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/0mega24/gowall/v3/config"
	"github.com/0mega24/gowall/v3/engine"
	"github.com/0mega24/gowall/v3/theme"
)

var update = flag.Bool("update", false, "update golden frames")

func testModel(t *testing.T) Model {
	t.Helper()
	f, err := config.Load("../../examples/configs/ansi16.toml")
	if err != nil {
		t.Fatal(err)
	}
	f.Appearance.Mode = "dark" // auto would ask the desktop and make the golden frames depend on it
	img := image.NewNRGBA(image.Rect(0, 0, 64, 32))
	for y := range 32 {
		for x := range 64 {
			img.SetNRGBA(x, y, color.NRGBA{uint8(x * 4), uint8(y * 8), uint8((x + y) * 2), 255})
		}
	}
	e := engine.New("unused", "unused", "unused", os.Getenv)
	result, err := e.GenerateFrom(context.Background(), f, img, "/pictures/forest.png")
	if err != nil {
		t.Fatal(err)
	}
	m := New(e, f, img, result.ImagePath, false)
	m.Theme = result.Theme
	return send(m, tea.WindowSizeMsg{Width: 80, Height: 24})
}

func send(m Model, msg tea.Msg) Model { next, _ := m.Update(msg); return next.(Model) }
func key(s string) tea.KeyPressMsg {
	switch s {
	case "tab":
		return tea.KeyPressMsg{Code: tea.KeyTab}
	case "shift+tab":
		return tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift}
	case "esc":
		return tea.KeyPressMsg{Code: tea.KeyEscape}
	case "up":
		return tea.KeyPressMsg{Code: tea.KeyUp}
	case "down":
		return tea.KeyPressMsg{Code: tea.KeyDown}
	case "left":
		return tea.KeyPressMsg{Code: tea.KeyLeft}
	case "right":
		return tea.KeyPressMsg{Code: tea.KeyRight}
	case "enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter}
	case "space":
		return tea.KeyPressMsg{Code: tea.KeySpace, Text: " "}
	case "backspace":
		return tea.KeyPressMsg{Code: tea.KeyBackspace}
	case "ctrl+s":
		return tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl}
	}
	return tea.KeyPressMsg{Code: []rune(s)[0], Text: s}
}

func checkFrame(t *testing.T, m Model, w, h int) string {
	t.Helper()
	text := ansi.Strip(m.View().Content)
	lines := strings.Split(text, "\n")
	if len(lines) != h {
		t.Fatalf("frame has %d lines, want %d", len(lines), h)
	}
	for i, line := range lines {
		if n := ansi.StringWidth(line); n != w {
			t.Fatalf("line %d has %d cells, want %d: %q", i, n, w, line)
		}
	}
	return text + "\n"
}

func TestFrames(t *testing.T) {
	for _, tc := range []struct {
		name     string
		keys     []string
		w, h     int
		workshop bool
	}{
		{"config", nil, 80, 24, false},
		{"palette", []string{"3"}, 80, 24, false},
		{"preview-dark", []string{"5"}, 80, 24, false},
		{"preview-light", []string{"5", "m"}, 80, 24, false},
		{"help-config", []string{"?"}, 80, 24, false},
		{"help-palette", []string{"3", "?"}, 80, 24, false},
		{"small", nil, 56, 16, false},
		{"adjust-red", []string{"2", "down", "S", "S", "L", "L"}, 80, 24, false},
		{"dirty", []string{"down", "down", "down", "down", "left"}, 80, 24, false},
		{"quit-warning", []string{"down", "down", "down", "down", "left", "q"}, 80, 24, false},
		{"config-input", []string{"down", "down", "down", "down", "enter", "0", ".", "0", "3"}, 80, 24, false},
		{"templates", []string{"4"}, 80, 24, true},
		{"templates-diff", []string{"4", "v", "v"}, 80, 24, true},
		{"apply-dialog", []string{"A"}, 80, 24, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := testModel(t)
			if tc.workshop {
				m, _ = workshop(t)
				diskFromLight(t, m)
			}
			m = press(m, tc.keys...)
			m = send(m, tea.WindowSizeMsg{Width: tc.w, Height: tc.h})
			got := checkFrame(t, m, tc.w, tc.h)
			checkBox(t, got)
			path := filepath.Join("testdata", tc.name+".golden")
			if *update {
				if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			want, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if got != string(want) {
				t.Fatalf("frame differs from %s:\n%s", path, got)
			}
		})
	}
}

// checkBox finds an overlay box in a frame and checks that its right corners line up with
// its side border.
func checkBox(t *testing.T, frame string) {
	t.Helper()
	left, right := -1, -1
	for i, line := range strings.Split(frame, "\n") {
		row := []rune(line)
		if left < 0 {
			left, right = slices.Index(row, '┌'), slices.Index(row, '┐')
			if left >= 0 && right < 0 {
				t.Fatalf("row %d: top border has no ┐", i)
			}
			continue
		}
		if right >= len(row) || row[left] != '│' && row[left] != '└' {
			return
		}
		if want := map[rune]rune{'│': '│', '└': '┘'}[row[left]]; row[right] != want {
			t.Fatalf("row %d: column %d is %q, want %q:\n%s", i, right, row[right], want, frame)
		}
	}
}

func TestStaleGeneration(t *testing.T) {
	m := testModel(t)
	m.generation = 2
	old := m.Theme.Dark.Background
	result := engine.Result{Theme: theme.Theme{Dark: theme.Sets{Background: theme.Color{R: 255}}}}
	m = send(m, generatedMsg{generation: 1, result: result})
	if m.Theme.Dark.Background != old {
		t.Fatal("stale generation replaced theme")
	}
	m = send(m, generatedMsg{generation: 2, result: result})
	if m.Theme.Dark.Background != result.Theme.Dark.Background {
		t.Fatal("current generation was ignored")
	}
}

func TestWarningCountStatus(t *testing.T) {
	m := testModel(t)
	m.generation = 1
	warn := theme.Diagnostic{Severity: "warn", Message: "low contrast"}
	result := engine.Result{Theme: theme.Theme{Diagnostics: []theme.Diagnostic{warn}}}
	m = send(m, generatedMsg{generation: 1, result: result})
	if m.status != "1 warning · low contrast" {
		t.Fatalf("status = %q", m.status)
	}
	result.Theme.Diagnostics = append(result.Theme.Diagnostics, warn)
	m = send(m, generatedMsg{generation: 1, result: result})
	if m.status != "2 warnings · low contrast" {
		t.Fatalf("status = %q", m.status)
	}
}

func TestRegenerationCommand(t *testing.T) {
	m := testModel(t)
	first := m.regenerate()
	second := m.regenerate()
	newer := second().(generatedMsg)
	older := first().(generatedMsg)
	if newer.err != nil || older.err != nil {
		t.Fatalf("generation errors: %v, %v", newer.err, older.err)
	}
	if newer.generation <= older.generation {
		t.Fatalf("generation counters = %d then %d; want increasing", older.generation, newer.generation)
	}
	m = send(m, newer)
	latest := m.Theme.Dark.Background
	older.result.Theme.Dark.Background = theme.Color{R: 255}
	m = send(m, older)
	if m.Theme.Dark.Background != latest {
		t.Fatal("older command overwrote latest generation")
	}
	initial := m.Init()().(generatedMsg)
	if initial.generation != m.generation || initial.err != nil {
		t.Fatalf("Init generation = %d, %v; want %d", initial.generation, initial.err, m.generation)
	}
}
