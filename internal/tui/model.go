// Package tui presents the keyboard-only colour workshop.
package tui

import (
	"context"
	"fmt"
	"image"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/0mega24/gowall/v3/config"
	"github.com/0mega24/gowall/v3/engine"
	"github.com/0mega24/gowall/v3/theme"
)

type Model struct {
	File          config.File
	Image         image.Image
	Theme         theme.Theme
	ImagePath     string
	engine        *engine.Engine
	tab           int
	configRow     int
	paletteRow    int
	mode          theme.Mode
	help          bool
	width, height int
	noColor       bool
	generation    uint64
	status        string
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
		m.status = ""
		if len(m.Theme.Diagnostics) > 0 {
			m.status = fmt.Sprintf("%d warnings · %s", len(m.Theme.Diagnostics), m.Theme.Diagnostics[0].Message)
		}
	case tea.KeyPressMsg:
		k := msg.String()
		if k == "q" || k == "ctrl+c" {
			return m, tea.Quit
		}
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
			m.tab = (m.tab + 1) % 5
		case "shift+tab":
			m.tab = (m.tab + 4) % 5
		case "1", "2", "3", "4", "5":
			m.tab = int(k[0] - '1')
		case "m":
			if m.mode == theme.Dark {
				m.mode = theme.Light
			} else {
				m.mode = theme.Dark
			}
		case "up", "k":
			if m.tab == 0 {
				m.configRow = max(0, m.configRow-1)
			}
			if m.tab == 2 {
				m.paletteRow = max(0, m.paletteRow-1)
			}
		case "down", "j":
			if m.tab == 0 {
				m.configRow = min(len(fields(m.File))-1, m.configRow+1)
			}
			if m.tab == 2 {
				m.paletteRow = min(len(paletteEntries(m))-1, m.paletteRow+1)
			}
		}
	}
	return m, nil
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
