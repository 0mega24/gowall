package tui

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/0mega24/gowall/v3/config"
	"github.com/0mega24/gowall/v3/theme"
)

type field struct{ stage, name, value, description string }

func fields(f config.File) []field {
	return []field{
		{"extract", "algorithm", f.Process.Algorithm, "How candidate colours are found: kmeans, mediancut or octree."},
		{"", "candidates", fmt.Sprint(f.Process.Candidates), "Colours asked from the image."},
		{"", "seed", fmt.Sprint(f.Process.Seed), "Same seed and same image give the same result."},
		{"", "sample_size", fmt.Sprint(f.Process.SampleSize), "Longest side is downscaled to this first."},
		{"filter", "merge_distance", fmt.Sprintf("%.3f", f.Process.MergeDistance), "OKLab ΔE under which two candidates merge; the more frequent one stays. 0.02 is about just noticeable."},
		{"match", "extends", f.Extends, "The config this one builds on: a file, or a GitHub link (a plugin). It gives the slot references."},
		{"pull", "strength", fmt.Sprintf("%.2f", f.Pairing.Strength), "0 keeps the image colour, 1 takes the reference hue."},
		{"", "tone_pull", fmt.Sprintf("%.2f", f.Pairing.TonePull), "How far lightness and chroma follow the reference."},
		{"blanket", "lightness", fmt.Sprintf("%+.2f", f.Blanket.Lightness), "Added to every paired colour."},
		{"", "chroma", fmt.Sprintf("%+.2f", f.Blanket.Chroma), "Relative: -0.20 is 20% less colourful."},
		{"", "hue", fmt.Sprintf("%g°", f.Blanket.Hue), "Degrees added to every hue."},
		{"relate", "brights.L", fmt.Sprintf("%+.2f", f.Brights.Lightness), "Bright slots against their normal slot."},
		{"", "brights.C", fmt.Sprintf("%+.2f", f.Brights.Chroma), "Relative chroma of bright slots."},
		{"", "brights.H", fmt.Sprintf("%g°", f.Brights.Hue), "Hue shift of bright slots."},
		{"context", "fg contrast", fmt.Sprintf("%g", f.Context.ForegroundContrast), "Minimum foreground against background."},
		{"", "ansi contrast", fmt.Sprintf("%.1f", f.Context.ANSIContrast), "Minimum slot against background; 0 is off."},
		{"", "min_distinct", fmt.Sprintf("%.2f", f.Context.MinDistinct), "Warn when two hue slots are closer."},
		{"apply", "mode", f.Appearance.Mode, "Which variant apply activates."},
	}
}

func renderConfig(m Model) []string {
	fs := fields(m.File)
	top := max(0, min(m.configRow-7, len(fs)-15))
	left := []string{m.muted(" stage    setting           value")}
	for i := top; i < top+15; i++ {
		f := fs[i]
		value := fmt.Sprintf("%-16s%10s", f.name, f.value)
		if i == m.configRow {
			value = m.paint(fmt.Sprintf("%-16s%12s", f.name, " ‹ "+f.value+" ›"), foreground, selection, true)
		} else {
			value = m.text(value)
		}
		left = append(left, m.muted(fmt.Sprintf(" %-9s", f.stage))+value)
	}
	more := ""
	if top+15 < len(fs) {
		more = fmt.Sprintf("   ↓ %d more", len(fs)-top-15)
	}
	left = append(left, m.muted(more))
	f := fs[m.configRow]
	right := []string{m.bold(f.name)}
	for line := range strings.SplitSeq(ansi.Wrap(f.description, 33, ""), "\n") {
		right = append(right, m.muted(line))
	}
	right = append(right, "", m.bold("candidates"), m.text(fmt.Sprintf("%d extracted → %d kept", len(m.Theme.Candidates), len(m.Theme.Kept))))
	for i := 0; i < len(m.Theme.Kept); i += 16 {
		var line strings.Builder
		for _, c := range m.Theme.Kept[i:min(i+16, len(m.Theme.Kept))] {
			line.WriteString(m.swatch(c.Color))
		}
		right = append(right, line.String())
	}
	right = append(right, "", m.muted("largest shares"))
	kept := slices.Clone(m.Theme.Kept)
	slices.SortFunc(kept, func(a, b theme.Candidate) int { return cmp.Compare(b.Share, a.Share) })
	for _, c := range kept[:min(4, len(kept))] {
		bar := m.paint(strings.Repeat(" ", max(1, int(c.Share*60+0.5))), "", "#4b5563", false)
		right = append(right, m.swatch(c.Color)+m.text(" "+c.Color.Hex()+" ")+bar+m.muted(fmt.Sprintf(" %.0f%%", c.Share*100)))
	}
	return two(left, 45, right, 33, m)
}
