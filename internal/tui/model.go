// Package tui presents the keyboard-only colour workshop.
package tui

import (
	"context"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/0mega24/gowall/v3/config"
	"github.com/0mega24/gowall/v3/engine"
	"github.com/0mega24/gowall/v3/theme"
)

// Model is the workshop state. Examples is the installed examples folder, used only to label
// templates; empty means unknown.
type Model struct {
	File          config.File
	Image         image.Image
	Theme         theme.Theme
	ImagePath     string
	Examples      string
	engine        *engine.Engine
	tab           int
	configRow     int
	adjustRow     int
	paletteRow    int
	templateRow   int
	view          int
	mode          theme.Mode
	help          bool
	width, height int
	noColor       bool
	generation    uint64
	status        string
	dirty         bool
	quitArmed     bool
	inputFor      string
	input         string
	templates     []tplView
	dialog        *engine.Report
}

type generatedMsg struct {
	generation uint64
	result     engine.Result
	err        error
}

func New(e *engine.Engine, f config.File, img image.Image, path string, noColor bool) Model {
	mode, _ := e.ResolveMode(context.Background(), f, "") // LoadConfig validated the appearance; auto asks the desktop.
	return Model{engine: e, File: f, Image: img, ImagePath: path, mode: mode, noColor: noColor}
}

func (m Model) Init() tea.Cmd { return m.generate() }

func (m *Model) regenerate() tea.Cmd {
	m.generation++
	return m.generate()
}

// Each command captures its input before Update can change the model again.
func (m Model) generate() tea.Cmd {
	return func() tea.Msg {
		result, err := m.engine.GenerateFrom(context.Background(), m.File, m.Image, m.ImagePath)
		return generatedMsg{generation: m.generation, result: result, err: err}
	}
}

// change keeps an edit of m.File that validates and regenerates; otherwise it restores old.
func (m *Model) change(old config.File) tea.Cmd {
	if _, err := m.File.Recipe(); err != nil {
		m.File = old
		m.status = err.Error()
		return nil
	}
	m.dirty = true
	return m.regenerate()
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case generatedMsg:
		if msg.generation != m.generation {
			return m, nil
		}
		if msg.err != nil {
			m.status = msg.err.Error()
			return m, nil
		}
		m.Theme = msg.result.Theme
		m.templates = loadTemplates(m)
		m.status = ""
		var warnings []theme.Diagnostic
		for _, d := range m.Theme.Diagnostics {
			if d.Severity == "warn" {
				warnings = append(warnings, d)
			}
		}
		if len(warnings) > 0 {
			noun := "warnings"
			if len(warnings) == 1 {
				noun = "warning"
			}
			m.status = fmt.Sprintf("%d %s · %s", len(warnings), noun, warnings[0].Message)
		}
	case tea.KeyPressMsg:
		return m.key(msg)
	}
	return m, nil
}

func (m Model) key(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	k := msg.String()
	if k == "ctrl+c" {
		return m, tea.Quit
	}
	if m.inputFor != "" {
		return m.typed(msg)
	}
	if m.dialog != nil {
		return m.dialogKey(k)
	}
	if k == "q" {
		if m.dirty && !m.quitArmed {
			m.quitArmed = true
			m.status = "unsaved changes: q again to quit"
			return m, nil
		}
		return m, tea.Quit
	}
	m.quitArmed = false
	if k == "?" {
		m.help = !m.help
		return m, nil
	}
	if k == "esc" {
		m.help = false
		return m, nil
	}
	if m.help {
		return m, nil
	}
	switch k {
	case "tab":
		m.setTab((m.tab + 1) % 5)
	case "shift+tab":
		m.setTab((m.tab + 4) % 5)
	case "1", "2", "3", "4", "5":
		m.setTab(int(k[0] - '1'))
	case "m":
		if m.mode == theme.Dark {
			m.mode = theme.Light
		} else {
			m.mode = theme.Dark
		}
		m.templates = loadTemplates(m)
	case "ctrl+s":
		if err := m.engine.SaveConfig(m.File); err != nil {
			m.status = err.Error()
			return m, nil
		}
		m.dirty = false
		name := filepath.Base(m.engine.ConfigPath())
		m.status = fmt.Sprintf("saved; old config kept as %s.bak", name)
	case "A":
		m.plan()
	case "o":
		m.inputFor, m.input = "image", ""
	case "up", "k":
		m.move(-1)
	case "down", "j":
		m.move(1)
	default:
		switch m.tab {
		case 0:
			return m.configKey(k)
		case 1:
			return m.adjustKey(k)
		case 3:
			m.templateKey(k)
		}
	}
	return m, nil
}

func (m *Model) setTab(tab int) {
	m.tab = tab
	if tab == 3 {
		m.templates = loadTemplates(*m) // the files on disk may have changed since
	}
}

func (m *Model) move(d int) {
	clamp := func(v, n int) int { return max(0, min(n-1, v+d)) }
	switch m.tab {
	case 0:
		m.configRow = clamp(m.configRow, len(fields(&m.File)))
	case 1:
		m.adjustRow = clamp(m.adjustRow, len(m.Theme.Trace))
	case 2:
		m.paletteRow = clamp(m.paletteRow, len(paletteEntries(*m)))
	case 3:
		m.templateRow = clamp(m.templateRow, len(m.templates))
	}
}

// typed edits the text input; enter keeps the value, esc drops it.
func (m Model) typed(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.inputFor = ""
	case "backspace":
		if r := []rune(m.input); len(r) > 0 {
			m.input = string(r[:len(r)-1])
		}
	case "enter":
		value := strings.TrimSpace(m.input)
		target := m.inputFor
		m.inputFor = ""
		if target == "image" {
			return m, m.open(value)
		}
		old := m.File
		if err := fields(&m.File)[m.configRow].set(value); err != nil {
			m.status = err.Error()
			return m, nil
		}
		return m, m.change(old)
	default:
		m.input += msg.Text
	}
	return m, nil
}

func (m *Model) open(path string) tea.Cmd {
	if rest, ok := strings.CutPrefix(path, "~/"); ok {
		if home, err := os.UserHomeDir(); err == nil {
			path = filepath.Join(home, rest)
		}
	}
	img, err := engine.DecodeImage(path)
	if err != nil {
		m.status = err.Error()
		return nil
	}
	m.Image, m.ImagePath = img, path
	return m.regenerate()
}

func (m Model) View() tea.View {
	var rows []string
	if m.width < 80 || m.height < 24 {
		rows = m.small()
	} else {
		rows = m.frame()
	}
	v := tea.NewView(strings.Join(rows, "\n"))
	v.AltScreen = true
	return v
}

func (m Model) shown() theme.Sets {
	if m.mode == theme.Light {
		return m.Theme.Light
	}
	return m.Theme.Dark
}

func (m Model) result() engine.Result {
	return engine.Result{File: m.File, Theme: m.Theme, ImagePath: m.ImagePath}
}
