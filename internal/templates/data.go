package templates

import (
	"cmp"
	"fmt"
	"path/filepath"
	"slices"

	"github.com/0mega24/gowall/v3/theme"
)

func colorData(c theme.Color) map[string]any {
	hex := c.Hex()
	return map[string]any{"hex": hex, "hex_raw": hex[1:], "rgb": fmt.Sprintf("%d, %d, %d", c.R, c.G, c.B), "r": c.R, "g": c.G, "b": c.B}
}

func Data(th theme.Theme, mode theme.Mode, image string) map[string]any {
	s := th.Variant(mode)
	ansi := make(map[string]any, 17)
	list := make([]map[string]any, 16)
	for i, c := range s.ANSI {
		list[i] = colorData(c)
		ansi[theme.SlotNames[i]] = list[i]
	}
	ansi["list"] = list
	tones := make([]map[string]any, 8)
	for i, c := range s.Tones {
		tones[i] = colorData(c)
	}
	colors := make(map[string]any, len(s.Colors))
	for name, c := range s.Colors {
		colors[name] = colorData(c)
	}
	kept := slices.Clone(th.Kept)
	slices.SortStableFunc(kept, func(a, b theme.Candidate) int { return cmp.Compare(b.Share, a.Share) })
	candidates := make([]map[string]any, len(kept))
	for i, c := range kept {
		candidates[i] = colorData(c.Color)
		candidates[i]["share"] = c.Share
	}
	return map[string]any{"mode": string(mode), "image": filepath.Base(image), "bg": colorData(s.Background), "fg": colorData(s.Foreground), "ansi": ansi, "tones": tones, "colors": colors, "candidates": candidates}
}
