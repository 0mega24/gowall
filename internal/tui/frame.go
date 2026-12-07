package tui

import (
	"fmt"
	"path/filepath"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/0mega24/gowall/v3/theme"
)

const (
	background = "#1d1f21"
	foreground = "#c5c8c6"
	dim        = "#707880"
	selection  = "#373b41"
	yellow     = "#f0c674"
	blue       = "#81a2be"
	red        = "#cc6666"
	green      = "#b5bd68"
)

func tabs() []string { return []string{"Config", "Adjust", "Palette", "Templates", "Preview"} }
func helpLines() []string {
	return []string{
		"↑↓ setting  ←→ change  enter type  o image  ctrl+s save  A apply  ? keys",
		"↑↓ slot  l/L c/C h/H tune  s/S strength  r ref  p pin  x reset  ? keys",
		"m dark/light  tab next  o image  ctrl+s save  A apply  ? keys  q quit",
		"↑↓ template  space on/off  v rendered/source/diff  A apply  ? keys",
		"m dark/light  tab next  ctrl+s save  A apply  ? keys  q quit",
	}
}

func (m Model) paint(s, fg, bg string, bold bool) string {
	if m.noColor {
		return s
	}
	style := lipgloss.NewStyle().Bold(bold)
	if fg != "" {
		style = style.Foreground(lipgloss.Color(fg))
	}
	if bg != "" {
		style = style.Background(lipgloss.Color(bg))
	}
	if strings.Contains(s, "\x1b[m") {
		// An inner reset also ends this style, so open it again after each one.
		open, _, _ := strings.Cut(style.Render("x"), "x")
		s = strings.ReplaceAll(s, "\x1b[m", "\x1b[m"+open)
	}
	return style.Render(s)
}
func (m Model) text(s string) string  { return m.paint(s, foreground, "", false) }
func (m Model) muted(s string) string { return m.paint(s, dim, "", false) }
func (m Model) bold(s string) string  { return m.paint(s, foreground, "", true) }
func (m Model) swatch(c theme.Color) string {
	if m.noColor {
		return c.Hex()
	}
	return m.paint("  ", "", c.Hex(), false)
}

func (m Model) swatches(colors []theme.Color) string {
	var b strings.Builder
	for _, c := range colors {
		b.WriteString(m.swatch(c))
	}
	return b.String()
}

func fit(s string, width int) string {
	s = ansi.Truncate(s, max(0, width), "")
	return s + strings.Repeat(" ", max(0, width-ansi.StringWidth(s)))
}

func bodyRows(rows []string) []string {
	out := make([]string, 17)
	for i := range out {
		if i < len(rows) {
			out[i] = rows[i]
		}
		out[i] = fit(out[i], 80)
	}
	return out
}

func two(left []string, lw int, right []string, rw int, m Model) []string {
	out := make([]string, 17)
	for i := range out {
		l, r := "", ""
		if i < len(left) {
			l = left[i]
		}
		if i < len(right) {
			r = right[i]
		}
		out[i] = fit(fit(l, lw)+m.muted("│ ")+fit(r, rw), 80)
	}
	return out
}

func (m Model) frame() []string {
	var tabrow strings.Builder
	for i, name := range tabs() {
		s := fmt.Sprintf(" %d %s ", i+1, name)
		if i == m.tab {
			tabrow.WriteString(m.paint(s, background, foreground, true))
		} else {
			tabrow.WriteString(m.muted(s))
		}
	}
	tabrow.WriteString(m.muted("  " + filepath.Base(m.ImagePath) + " · " + string(m.mode)))
	if m.dirty {
		tabrow.WriteString(m.paint(" ●", yellow, "", false))
	}
	v := m.shown()
	output := m.muted(" out ") + m.swatches(v.ANSI[:]) + m.muted("  bg ") + m.swatch(v.Background) + m.muted(" fg ") + m.swatch(v.Foreground)
	stages := []string{"extract", "filter", "match", "pull", "blanket", "per-slot", "relate", "context", "pin"}
	lit := [][]int{{0, 1}, {2, 3, 4, 5, 6, 7, 8}, {}, {}, {7}}
	var stage strings.Builder
	stage.WriteString(" ")
	for i, name := range stages {
		active := false
		for _, j := range lit[m.tab] {
			if i == j {
				active = true
			}
		}
		if active {
			stage.WriteString(m.paint(name, blue, "", true))
		} else {
			stage.WriteString(m.muted(name))
		}
		if i < 8 {
			stage.WriteString(m.muted(" › "))
		}
	}
	if m.tab == 2 {
		stage.WriteString(m.paint("  sets", blue, "", true))
	}
	if m.tab == 3 {
		stage.WriteString(m.paint("  templates", blue, "", true))
	}
	var body []string
	switch m.tab {
	case 0:
		body = renderConfig(m)
	case 1:
		body = renderAdjust(m)
	case 2:
		body = renderPalette(m)
	case 3:
		body = renderTemplates(m)
	default:
		body = renderPreview(m)
	}
	rule := m.muted(strings.Repeat("─", 80))
	rows := []string{tabrow.String(), output, stage.String(), rule}
	rows = append(rows, body...)
	status := m.paint(" "+m.status, yellow, "", false)
	if m.inputFor != "" {
		status = m.bold(" "+m.inputFor+": ") + m.text(m.input+"▏") + m.muted("  enter keeps · esc drops")
	}
	rows = append(rows, rule, status, m.keyLine())
	for i := range rows {
		rows[i] = fit(rows[i], 80)
	}
	if m.dialog != nil {
		box := m.applyBox()
		top := (24 - len(box)) / 2
		for i, line := range box {
			rows[top+i] = ansi.Cut(rows[top+i], 0, 16) + line + ansi.Cut(rows[top+i], 64, 80)
		}
	}
	if m.help {
		box := m.helpBox()
		top := (24 - len(box)) / 2
		for i, line := range box {
			rows[top+i] = ansi.Cut(rows[top+i], 0, 10) + line + ansi.Cut(rows[top+i], 70, 80)
		}
	}
	if !m.noColor {
		for i := range rows {
			rows[i] = m.paint(rows[i], foreground, background, false)
		}
	}
	return rows
}

func (m Model) keyLine() string {
	var parts []string
	for p := range strings.SplitSeq(helpLines()[m.tab], "  ") {
		k, rest, ok := strings.Cut(p, " ")
		s := m.bold(k)
		if ok {
			s += m.muted(" " + rest)
		}
		parts = append(parts, s)
	}
	return " " + strings.Join(parts, m.muted("  "))
}

func tabKeys(tab int) [][2]string {
	return [][][2]string{
		{{"← →", "step the selected value"}, {"enter", "type a value, then enter or esc"}, {"o", "open another image"}},
		{{"l/L c/C h/H", "lightness, chroma, hue  − / +"}, {"s/S", "pull strength  − / +"}, {"r  p  x", "reference, pin, reset slot"}},
		{{"m", "show dark or light variant"}, {"enter", "copy the selected hex"}},
		{{"space", "enable or disable"}, {"v", "rendered, source, diff"}},
		{{"m", "which variant is shown first"}},
	}[tab]
}

func (m Model) helpBox() []string {
	// The border keeps the frame background, as in applyBox.
	side := m.paint("│", dim, background, false)
	line := func(s string) string {
		return side + m.paint(fit(" "+s, 58), foreground, selection, false) + side
	}
	heading := func(s string) string { return line(m.paint(s, blue, "", true)) }
	key := func(k, d string) string { return line(m.paint(fmt.Sprintf(" %-16s", k), yellow, "", true) + m.text(d)) }
	name := tabs()[m.tab]
	top := m.muted("┌─ ") + m.bold("keys · "+name) + m.muted(" "+strings.Repeat("─", 30-len(name))+" ? or esc closes ─┐")
	rows := []string{m.paint(fit(top, 60), foreground, background, false), heading("move"), key("tab  shift+tab", "next or previous tab"), key("1 … 5", "jump to a tab"), key("↑ ↓   j k", "move in the list"), heading("this tab")}
	for _, k := range tabKeys(m.tab) {
		rows = append(rows, key(k[0], k[1]))
	}
	rows = append(rows, heading("anywhere"), key("ctrl+s", "save config (old one kept as .bak)"), key("A", "review and apply"), key("q", "quit; twice if unsaved"), m.paint("└"+strings.Repeat("─", 58)+"┘", dim, background, false))
	return rows
}

func (m Model) small() []string {
	rows := make([]string, max(0, m.height))
	for i := range rows {
		switch i {
		case 6:
			rows[i] = "          " + m.bold("gowall needs at least 80×24")
		case 7:
			rows[i] = m.muted(fmt.Sprintf("          this terminal is %d×%d", m.width, m.height))
		case 9:
			rows[i] = m.muted("          make it larger, or: ") + m.bold("q") + m.muted(" quit  ") + m.bold("?") + m.muted(" keys")
		}
		rows[i] = fit(rows[i], m.width)
	}
	return rows
}
