package tui

import (
	"fmt"
	"maps"
	"math"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/0mega24/gowall/v3/config"
	"github.com/0mega24/gowall/v3/theme"
)

// output is the shown colour of trace entry i.
func (m Model) output(i int) theme.Color {
	v := m.shown()
	switch {
	case i < 16:
		return v.ANSI[i]
	case i == 16:
		return v.Background
	case i == 17:
		return v.Foreground
	}
	return v.Colors[m.Theme.Trace[i].Name]
}

// spec returns the overrides of trace entry i in the shape both slot kinds share.
func (m Model) spec(i int) config.ExtraSpec {
	tr := m.Theme.Trace[i]
	if tr.Extra {
		return m.File.Colors[tr.Name]
	}
	s := m.File.Slots[tr.Name]
	return config.ExtraSpec{Reference: s.Reference, Strength: s.Strength, Adjust: s.Adjust, Pin: s.Pin}
}

// editSlot changes the selected slot. The maps are cloned because a running generation reads
// the old ones.
func (m *Model) editSlot(edit func(s *config.ExtraSpec)) {
	tr := m.Theme.Trace[m.adjustRow]
	s := m.spec(m.adjustRow)
	edit(&s)
	if tr.Extra {
		m.File.Colors = maps.Clone(m.File.Colors)
		if m.File.Colors == nil {
			m.File.Colors = make(map[string]config.ExtraSpec)
		}
		m.File.Colors[tr.Name] = s
		return
	}
	m.File.Slots = maps.Clone(m.File.Slots)
	if m.File.Slots == nil {
		m.File.Slots = make(map[string]config.SlotSpec)
	}
	slot := m.File.Slots[tr.Name]
	slot.Reference, slot.Strength, slot.Adjust, slot.Pin = s.Reference, s.Strength, s.Adjust, s.Pin
	m.File.Slots[tr.Name] = slot
}

func round(v float64) float64 { return math.Round(v*1e6) / 1e6 }

func (m Model) adjustKey(k string) (tea.Model, tea.Cmd) {
	if m.adjustRow >= len(m.Theme.Trace) {
		return m, nil
	}
	out := m.output(m.adjustRow)
	steps := map[string]func(s *config.ExtraSpec){
		"l": func(s *config.ExtraSpec) { s.Adjust.Lightness = round(s.Adjust.Lightness - 0.01) },
		"L": func(s *config.ExtraSpec) { s.Adjust.Lightness = round(s.Adjust.Lightness + 0.01) },
		"c": func(s *config.ExtraSpec) { s.Adjust.Chroma = round(s.Adjust.Chroma - 0.05) },
		"C": func(s *config.ExtraSpec) { s.Adjust.Chroma = round(s.Adjust.Chroma + 0.05) },
		"h": func(s *config.ExtraSpec) { s.Adjust.Hue = round(s.Adjust.Hue - 5) },
		"H": func(s *config.ExtraSpec) { s.Adjust.Hue = round(s.Adjust.Hue + 5) },
		"s": func(s *config.ExtraSpec) { s.Strength = m.strength(s, -0.05) },
		"S": func(s *config.ExtraSpec) { s.Strength = m.strength(s, 0.05) },
		"p": func(s *config.ExtraSpec) {
			if s.Pin != nil {
				s.Pin = nil
			} else {
				s.Pin = &out
			}
		},
		"x": func(s *config.ExtraSpec) { s.Adjust, s.Strength, s.Pin = config.Tuning{}, nil, nil },
		"r": func(s *config.ExtraSpec) { s.Reference = &out },
	}
	edit, ok := steps[k]
	if !ok {
		return m, nil
	}
	old := m.File
	m.editSlot(edit)
	return m, m.change(old)
}

func (m Model) strength(s *config.ExtraSpec, d float64) *float64 {
	v := m.File.Pairing.Strength
	if s.Strength != nil {
		v = *s.Strength
	}
	v = round(v + d)
	return &v
}

// shortCode is the short name of a diagnostic code, such as far for far-match.
func shortCode(code string) string {
	short, _, _ := strings.Cut(code, "-")
	return short
}

func (m Model) slotDiagnostics(name string) []theme.Diagnostic {
	var out []theme.Diagnostic
	for _, d := range m.Theme.Diagnostics {
		if d.Slot == name && (d.Mode == "" || d.Mode == m.mode) {
			out = append(out, d)
		}
	}
	return out
}

func renderAdjust(m Model) []string {
	trace := m.Theme.Trace
	if len(trace) == 0 {
		return bodyRows([]string{m.muted(" generating…")})
	}
	top := max(0, min(m.adjustRow-8, len(trace)-16))
	left := []string{m.muted(fmt.Sprintf("   slot          ref img out  %d-%d/%d", top+1, min(top+16, len(trace)), len(trace)))}
	blank := "  "
	for i := top; i < min(top+16, len(trace)); i++ {
		tr := trace[i]
		mark, name := "  ", m.text(fmt.Sprintf("%-14s", tr.Name))
		if i == m.adjustRow {
			mark, name = m.paint("▸ ", yellow, "", false), m.paint(fmt.Sprintf("%-14s", tr.Name), foreground, selection, true)
		}
		ref, img := blank, blank
		if tr.Reference != nil {
			ref, img = m.swatch(*tr.Reference), m.swatch(m.Theme.Kept[tr.Candidate].Color)
		}
		row := mark + name + " " + ref + "  " + img + "  " + m.swatch(m.output(i)) + " "
		if ds := m.slotDiagnostics(tr.Name); len(ds) > 0 {
			color := dim
			if ds[0].Severity == "warn" {
				color = yellow
			}
			row += m.paint(shortCode(ds[0].Code), color, "", false)
		}
		left = append(left, row)
	}
	return two(left, 37, adjustTrace(m), 41, m)
}

func adjustTrace(m Model) []string {
	tr := m.Theme.Trace[m.adjustRow]
	s := m.spec(m.adjustRow)
	strength := m.File.Pairing.Strength
	if s.Strength != nil {
		strength = *s.Strength
	}
	right := []string{m.bold(tr.Name) + m.muted("   strength ") + m.text(fmt.Sprintf("%.2f", strength))}
	if tr.Reference != nil {
		kept := m.Theme.Kept[tr.Candidate].Color
		right = append(right,
			m.muted("reference ")+m.swatch(*tr.Reference)+m.text(" "+tr.Reference.Hex()),
			m.muted(fmt.Sprintf("%-10s", fmt.Sprintf("image #%d", tr.Candidate)))+m.swatch(kept)+m.text(" "+kept.Hex())+m.muted(fmt.Sprintf("  ΔE %.3f", tr.Distance)))
	} else {
		from := "derived"
		if i := m.adjustRow; i >= 8 && i < 16 {
			from = "derived from " + theme.SlotNames[i-8] + " through [brights]"
		} else if e := m.File.Colors[tr.Name]; tr.Extra && e.From != "" {
			from = "derived from " + e.From
		}
		right = append(right, m.muted(from))
	}
	right = append(right, "", m.muted("stage     colour     L     C       H"))
	for _, st := range tr.Stages {
		if st.Stage == theme.Extract || st.Stage == theme.Filter || st.Stage == theme.Pin || st.Mode != "" && st.Mode != m.mode {
			continue
		}
		l, c, h := st.Color.OKLCH()
		right = append(right, m.text(fmt.Sprintf("%-10s", st.Stage))+m.swatch(st.Color)+m.text(" "+st.Color.Hex()+" ")+m.muted(fmt.Sprintf("%.2f %.3f %4.0f", l, c, h)))
	}
	pin := m.muted("none")
	if s.Pin != nil {
		pin = m.swatch(*s.Pin) + m.text(" "+s.Pin.Hex())
	}
	right = append(right, m.text("pin       ")+pin)
	if s.Adjust != (config.Tuning{}) {
		right = append(right, m.muted("adjust    ")+m.text(fmt.Sprintf("L%+.2f C%+.2f H%+g", s.Adjust.Lightness, s.Adjust.Chroma, s.Adjust.Hue)))
	}
	ds := m.slotDiagnostics(tr.Name)
	for _, d := range ds[:min(2, len(ds))] {
		right = append(right, m.paint(fmt.Sprintf("%s: %s", d.Stage, d.Message), yellow, "", false))
	}
	return right
}
