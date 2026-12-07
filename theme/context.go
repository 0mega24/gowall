package theme

import (
	"fmt"
	"math"
	"slices"

	"github.com/0mega24/golor/v2/contrast"
	"github.com/0mega24/golor/v2/convert"
)

func colorRatio(a, b Color) float64 { return contrast.Ratio(toGolor(a), toGolor(b)) }

// fitContrast searches only lightness, first away from the background. If that endpoint cannot
// meet the target, it tries the opposite endpoint. If neither can, it returns the higher-ratio one.
// Testing rounded RGB colors during the search makes the returned ratio meet the target.
func fitContrast(c, bg Color, target float64) (Color, float64) {
	return fitContrastLCH(toLCH(c), c, bg, target)
}

func fitContrastLCH(lch convert.OKLCH, c, bg Color, target float64) (Color, float64) {
	if target == 0 || colorRatio(c, bg) >= target {
		return c, 0
	}
	originalL := lch.L
	endpoint := 0.0
	if lch.L > toLCH(bg).L || (lch.L == toLCH(bg).L && colorRatio(Color{255, 255, 255}, bg) > colorRatio(Color{}, bg)) {
		endpoint = 1
	}
	end := lch
	end.L = endpoint
	best := fromLCH(end)
	if ratio := colorRatio(best, bg); ratio < target {
		end.L = 1 - endpoint
		opposite := fromLCH(end)
		oppositeRatio := colorRatio(opposite, bg)
		if oppositeRatio <= ratio {
			return best, endpoint - originalL
		}
		endpoint = end.L
		if oppositeRatio < target {
			return opposite, endpoint - originalL
		}
	}
	low, high := 0.0, 1.0
	for range 40 {
		f := (low + high) / 2
		probe := lch
		probe.L = lch.L + (endpoint-lch.L)*f
		if colorRatio(fromLCH(probe), bg) >= target {
			high = f
		} else {
			low = f
		}
	}
	l := lch.L + (endpoint-lch.L)*high
	lch.L = l
	return fromLCH(lch), l - originalL
}

// Dark black may sit near the background (CLIs use it as a fill), but light white may not: CLIs
// draw secondary text in white, so it must stay readable on a light background.
func contrastExempt(i int, mode Mode) bool {
	return mode == Dark && i == 0
}

func applyContext(input []Color, source []convert.OKLCH, settings Context, mode Mode) ([]Color, []Diagnostic) {
	output := slices.Clone(input)
	bg := input[16]
	var diagnostics []Diagnostic
	var shifts [16]float64
	for i := range shifts {
		if !contrastExempt(i, mode) {
			output[i], shifts[i] = fitContrastLCH(source[i], input[i], bg, settings.ANSIContrast)
		}
	}
	for i := range 8 {
		if shifts[i] == 0 || shifts[i+8] == 0 {
			continue
		}
		magnitude := math.Max(math.Abs(shifts[i]), math.Abs(shifts[i+8]))
		for _, j := range []int{i, i + 8} {
			lch := source[j]
			lch.L = clampL(lch.L + math.Copysign(magnitude, shifts[j]))
			output[j] = fromLCH(lch)
		}
	}
	output[17], _ = fitContrastLCH(source[17], input[17], bg, settings.ForegroundContrast)
	for i := range 18 {
		if i == 16 || contrastExempt(i, mode) {
			continue
		}
		target := settings.ANSIContrast
		if i == 17 {
			target = settings.ForegroundContrast
		}
		if output[i] != input[i] {
			diagnostics = append(diagnostics, diagnostic("info", "contrast-adjusted", ContextStage, SlotNames[i], mode, "lightness moved to fit contrast"))
		}
		if colorRatio(output[i], bg) < target {
			diagnostics = append(diagnostics, diagnostic("warn", "contrast-unmet", ContextStage, SlotNames[i], mode, "lightness endpoint cannot meet contrast target"))
		}
	}
	hueSlots := []int{1, 2, 3, 4, 5, 6, 9, 10, 11, 12, 13, 14}
	for a, i := range hueSlots {
		for _, j := range hueSlots[a+1:] {
			if convert.DeltaEOK(toGolor(output[i]), toGolor(output[j])) < settings.MinDistinct {
				diagnostics = append(diagnostics, diagnostic("warn", "indistinct", ContextStage, SlotNames[i], mode, fmt.Sprintf("too close to %s", SlotNames[j])))
			}
		}
	}
	return output, diagnostics
}
