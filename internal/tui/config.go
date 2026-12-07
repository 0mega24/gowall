package tui

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/0mega24/gowall/v3/config"
	"github.com/0mega24/gowall/v3/theme"
)

// A field points into the config it was built from: ptr is a *string, *int, *int64 or *float64;
// nil is read-only. ← → add step, or cycle choices for a string.
type field struct {
	stage, name, value, description string
	ptr                             any
	step                            float64
	choices                         []string
}

func fields(f *config.File) []field {
	return []field{
		{"extract", "algorithm", f.Process.Algorithm, "How candidate colours are found: kmeans, mediancut or octree.", &f.Process.Algorithm, 0, []string{"kmeans", "mediancut", "octree"}},
		{"", "candidates", fmt.Sprint(f.Process.Candidates), "Colours asked from the image.", &f.Process.Candidates, 1, nil},
		{"", "seed", fmt.Sprint(f.Process.Seed), "Same seed and same image give the same result.", &f.Process.Seed, 1, nil},
		{"", "sample_size", fmt.Sprint(f.Process.SampleSize), "Longest side is downscaled to this first.", &f.Process.SampleSize, 64, nil},
		{"filter", "merge_distance", fmt.Sprintf("%.3f", f.Process.MergeDistance), "OKLab ΔE under which two candidates merge; the more frequent one stays. 0.02 is about just noticeable.", &f.Process.MergeDistance, 0.005, nil},
		{"match", "extends", f.Extends, "The config this one builds on: a file, or a GitHub link (a plugin). It gives the slot references. Edit it in the file.", nil, 0, nil},
		{"pull", "strength", fmt.Sprintf("%.2f", f.Pairing.Strength), "0 keeps the image colour, 1 takes the reference hue.", &f.Pairing.Strength, 0.05, nil},
		{"", "tone_pull", fmt.Sprintf("%.2f", f.Pairing.TonePull), "How far lightness and chroma follow the reference.", &f.Pairing.TonePull, 0.05, nil},
		{"blanket", "lightness", fmt.Sprintf("%+.2f", f.Blanket.Lightness), "Added to every paired colour.", &f.Blanket.Lightness, 0.01, nil},
		{"", "chroma", fmt.Sprintf("%+.2f", f.Blanket.Chroma), "Relative: -0.20 is 20% less colourful.", &f.Blanket.Chroma, 0.05, nil},
		{"", "hue", fmt.Sprintf("%g°", f.Blanket.Hue), "Degrees added to every hue.", &f.Blanket.Hue, 5, nil},
		{"relate", "brights.L", fmt.Sprintf("%+.2f", f.Brights.Lightness), "Bright slots against their normal slot.", &f.Brights.Lightness, 0.01, nil},
		{"", "brights.C", fmt.Sprintf("%+.2f", f.Brights.Chroma), "Relative chroma of bright slots.", &f.Brights.Chroma, 0.05, nil},
		{"", "brights.H", fmt.Sprintf("%g°", f.Brights.Hue), "Hue shift of bright slots.", &f.Brights.Hue, 5, nil},
		{"context", "fg contrast", fmt.Sprintf("%g", f.Context.ForegroundContrast), "Minimum foreground against background.", &f.Context.ForegroundContrast, 0.5, nil},
		{"", "ansi contrast", fmt.Sprintf("%.1f", f.Context.ANSIContrast), "Minimum slot against background; 0 is off.", &f.Context.ANSIContrast, 0.5, nil},
		{"", "min_distinct", fmt.Sprintf("%.2f", f.Context.MinDistinct), "Warn when two hue slots are closer.", &f.Context.MinDistinct, 0.01, nil},
		{"apply", "mode", f.Appearance.Mode, "Which variant apply activates.", &f.Appearance.Mode, 0, []string{"auto", "dark", "light"}},
	}
}

func (fd field) stepBy(d int) {
	switch p := fd.ptr.(type) {
	case *string:
		n := len(fd.choices)
		*p = fd.choices[((slices.Index(fd.choices, *p)+d)%n+n)%n]
	case *int:
		*p += d * int(fd.step)
	case *int64:
		*p += int64(d) * int64(fd.step)
	case *float64:
		// Round off float noise so 0.04 - 0.005 shows and saves as 0.035.
		*p = math.Round((*p+float64(d)*fd.step)*1e6) / 1e6
	}
}

func (fd field) set(s string) error {
	var err error
	switch p := fd.ptr.(type) {
	case nil:
		return fmt.Errorf("%s: edit it in the config file", fd.name)
	case *string:
		*p = s
	case *int:
		var v int
		if v, err = strconv.Atoi(s); err == nil {
			*p = v
		}
	case *int64:
		var v int64
		if v, err = strconv.ParseInt(s, 10, 64); err == nil {
			*p = v
		}
	case *float64:
		var v float64
		if v, err = strconv.ParseFloat(strings.TrimSuffix(s, "°"), 64); err == nil {
			*p = v
		}
	}
	if err != nil {
		return fmt.Errorf("%s: %q is not a number", fd.name, s)
	}
	return nil
}

func (m Model) configKey(k string) (tea.Model, tea.Cmd) {
	old := m.File
	fd := fields(&m.File)[m.configRow]
	switch {
	case k == "enter" && fd.ptr != nil:
		m.inputFor, m.input = fd.name, ""
		return m, nil
	case (k == "left" || k == "right") && fd.ptr != nil:
		d := 1
		if k == "left" {
			d = -1
		}
		fd.stepBy(d)
		return m, m.change(old)
	}
	return m, nil
}

func renderConfig(m Model) []string {
	fs := fields(&m.File)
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
