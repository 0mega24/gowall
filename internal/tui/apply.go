package tui

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"
)

// plan opens the apply dialog with a dry run of the in-memory config.
func (m *Model) plan() {
	ctx := context.Background()
	mode, err := m.engine.ResolveMode(ctx, m.File, "")
	if err != nil {
		m.status = err.Error()
		return
	}
	report, err := m.engine.ApplyResult(ctx, m.result(), mode, true)
	if err != nil {
		m.status = err.Error()
		return
	}
	m.dialog = &report
}

func (m Model) dialogKey(k string) (tea.Model, tea.Cmd) {
	switch k {
	case "n", "esc":
		m.dialog = nil
	case "y":
		report, err := m.engine.ApplyResult(context.Background(), m.result(), m.dialog.Mode, false)
		m.dialog = nil
		if err != nil {
			m.status = err.Error()
			return m, nil
		}
		written := 0
		for _, t := range report.Targets {
			if t.Status != "unchanged" {
				written++
			}
		}
		m.status = fmt.Sprintf("applied %d files · gowall restore undoes", written)
		m.templates = loadTemplates(m)
	}
	return m, nil
}

func (m Model) applyBox() []string {
	const w = 48
	// The border keeps the frame background: a shaded border cell shows shade outside its line.
	side := m.paint("│", dim, background, false)
	line := func(s string) string {
		return side + m.paint(fit(" "+s, w-2), foreground, selection, false) + side
	}
	rows := []string{
		m.paint(fit(m.muted("┌─ ")+m.bold("apply")+m.muted(" "+strings.Repeat("─", w-10)+"┐"), w), foreground, background, false),
		line(m.text(fmt.Sprintf("%s variant from %s", m.dialog.Mode, filepath.Base(m.ImagePath)))),
		line(""),
	}
	if len(m.dialog.Targets) == 0 {
		rows = append(rows, line(m.muted("nothing to apply: enable a template on tab 4")))
	}
	const most = 8
	for i, t := range m.dialog.Targets {
		if i == most {
			rows = append(rows, line(m.muted(fmt.Sprintf("… %d more", len(m.dialog.Targets)-most))))
			break
		}
		color := map[string]string{"new": green, "changed": yellow}[t.Status]
		if color == "" {
			color = dim
		}
		short := filepath.Join(filepath.Base(filepath.Dir(t.Target)), filepath.Base(t.Target))
		rows = append(rows, line(m.text(fmt.Sprintf("%-11s", t.Template))+m.muted(fit(short, 22))+m.paint(" "+t.Status, color, "", false)))
	}
	rows = append(rows, line(""), line(m.muted("backups and journal first; restore undoes it")),
		line(m.text("             ")+m.bold("y")+m.text(" apply      ")+m.bold("n")+m.text(" cancel")),
		m.paint("└"+strings.Repeat("─", w-2)+"┘", dim, background, false))
	return rows
}
