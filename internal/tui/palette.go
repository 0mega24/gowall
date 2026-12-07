package tui

import (
	"fmt"
	"slices"
	"strings"

	"github.com/0mega24/gowall/v3/theme"
)

type paletteEntry struct {
	name  string
	color theme.Color
}

func paletteEntries(m Model) []paletteEntry {
	v := m.shown()
	entries := []paletteEntry{{"background", v.Background}, {"foreground", v.Foreground}}
	for i, c := range v.ANSI {
		entries = append(entries, paletteEntry{theme.SlotNames[i], c})
	}
	names := make([]string, 0, len(v.Colors))
	for name := range v.Colors {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		entries = append(entries, paletteEntry{name, v.Colors[name]})
	}
	return entries
}

func renderPalette(m Model) []string {
	v := m.shown()
	hex := func(c theme.Color, index int) string {
		if index == m.paletteRow {
			return m.paint(c.Hex(), foreground, selection, true)
		}
		return m.text(c.Hex())
	}
	rows := []string{m.bold(" special") + m.muted("   background ") + m.swatch(v.Background) + " " + hex(v.Background, 0) + m.muted("   foreground ") + m.swatch(v.Foreground) + " " + hex(v.Foreground, 1), "", m.bold(" ansi") + m.muted("   "+string(m.mode)+" variant")}
	for row := range 4 {
		label := " normal "
		if row >= 2 {
			label = " bright "
		}
		var line strings.Builder
		line.WriteString(m.muted(label))
		for i := row * 4; i < row*4+4; i++ {
			line.WriteString(m.muted(fmt.Sprintf("%3d ", i)) + m.swatch(v.ANSI[i]) + " " + hex(v.ANSI[i], i+2) + "    ")
		}
		rows = append(rows, line.String())
	}
	rows = append(rows, "", m.bold(" tones")+"   "+m.swatches(v.Tones[:]), "")
	var candidates strings.Builder
	candidates.WriteString(m.bold(" candidates") + "  ")
	for _, c := range m.Theme.Kept {
		candidates.WriteString(m.swatch(c.Color))
	}
	rows = append(rows, candidates.String(), "", m.muted(" slot names: ")+m.text(".ansi.red .ansi.bright_blue .bg .fg .tones .colors.<name>"), m.muted(" each colour: ")+m.text(".hex .hex_raw .rgb .r .g .b   {{ alpha .bg 0.9 }}"))
	entries := paletteEntries(m)
	for i := 18; i < len(entries); i++ {
		e := entries[i]
		rows = append(rows, m.bold(" "+e.name)+" "+m.swatch(e.color)+" "+hex(e.color, i))
	}
	top := 0
	if m.paletteRow >= 18 {
		top = max(0, 14+m.paletteRow-18-16)
	}
	return bodyRows(rows[top:])
}
