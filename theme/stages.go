package theme

import (
	"cmp"
	"fmt"
	"image"
	"math"
	"slices"

	"github.com/0mega24/golor/v2"
	"github.com/0mega24/golor/v2/convert"
	"github.com/0mega24/golor/v2/palette"

	"github.com/0mega24/gowall/v3/internal/assign"
)

func toGolor(c Color) golor.Color   { return golor.RGB(c.R, c.G, c.B) }
func fromGolor(c golor.Color) Color { return Color{c.R8(), c.G8(), c.B8()} }
func toLCH(c Color) convert.OKLCH   { return convert.ToOKLCH(toGolor(c)) }
func fromLCH(c convert.OKLCH) Color { return fromGolor(convert.FromOKLCHMapped(c)) }
func wrapHue(h float64) float64     { return math.Mod(math.Mod(h, 360)+360, 360) }
func clampL(l float64) float64      { return math.Max(0, math.Min(1, l)) }

func sampleImage(img image.Image, limit int) image.Image {
	if img == nil || limit == 0 {
		return img
	}
	b := img.Bounds()
	longest := max(b.Dx(), b.Dy())
	if longest <= limit {
		return img
	}
	w, h := max(1, b.Dx()*limit/longest), max(1, b.Dy()*limit/longest)
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			dst.Set(x, y, img.At(b.Min.X+x*b.Dx()/w, b.Min.Y+y*b.Dy()/h))
		}
	}
	return dst
}

func extractCandidates(img image.Image, p Process) ([]Candidate, error) {
	algorithm := palette.KMeans
	switch p.Algorithm {
	case "mediancut":
		algorithm = palette.MedianCut
	case "octree":
		algorithm = palette.Octree
	}
	swatches := palette.ExtractWeighted(sampleImage(img, p.SampleSize), p.Candidates, palette.WithAlgorithm(algorithm), palette.WithSeed(p.Seed), palette.WithMaxIterations(p.MaxIterations))
	if len(swatches) == 0 {
		return nil, fmt.Errorf("extract: image has no visible pixels")
	}
	result := make([]Candidate, len(swatches))
	for i, s := range swatches {
		result[i] = Candidate{fromGolor(s.Color), s.Weight}
	}
	return result, nil
}

func filterCandidates(input []Candidate, distance float64) []Candidate {
	candidates := slices.Clone(input)
	slices.SortStableFunc(candidates, func(a, b Candidate) int { return cmp.Compare(b.Share, a.Share) })
	kept := make([]Candidate, 0, len(candidates))
	for _, c := range candidates {
		merged := false
		for i := range kept {
			if convert.DeltaEOK(toGolor(c.Color), toGolor(kept[i].Color)) < distance {
				kept[i].Share += c.Share
				merged = true
				break
			}
		}
		if !merged {
			kept = append(kept, c)
		}
	}
	return kept
}

func pullColor(c, ref convert.OKLCH, strength, tone float64) convert.OKLCH {
	if c.C < 0.02 {
		c.H = ref.H
	}
	c.H = wrapHue(c.H + strength*(wrapHue(ref.H-c.H+180)-180))
	c.L += (ref.L - c.L) * strength * tone
	c.C += (ref.C - c.C) * strength * tone
	return c
}

func tuneColor(c convert.OKLCH, t Tuning) convert.OKLCH {
	c.L = clampL(c.L + t.Lightness)
	c.C *= 1 + t.Chroma
	c.H = wrapHue(c.H + t.Hue)
	return c
}

func adjustSlot(c convert.OKLCH, s SlotSpec) convert.OKLCH {
	c = tuneColor(c, s.Adjust)
	if s.LockLightness != nil {
		c.L = *s.LockLightness
	}
	if s.LockChroma != nil {
		c.C = *s.LockChroma
	}
	if s.LockHue != nil {
		c.H = wrapHue(*s.LockHue)
	}
	return c
}

func diagnostic(severity, code string, stage Stage, slot string, mode Mode, message string) Diagnostic {
	return Diagnostic{severity, code, stage, slot, mode, message}
}

func matchSlots(kept []Candidate, r Recipe) ([]SlotTrace, []Diagnostic) {
	names := append(slices.Clone(SlotNames), sortedKeys(r.Colors)...)
	traces := make([]SlotTrace, len(names))
	rows := make([]int, 0, len(names))
	cost := make([][]float64, 0, len(names))
	for i, name := range names {
		ref := r.Slots[name].Reference
		if i >= len(SlotNames) {
			ref = r.Colors[name].Reference
		}
		traces[i] = SlotTrace{Name: name, Extra: i >= len(SlotNames), Candidate: -1}
		if ref == nil {
			continue
		}
		copied := *ref
		traces[i].Reference = &copied
		rows = append(rows, i)
		distances := make([]float64, len(kept))
		for j, c := range kept {
			distances[j] = convert.DeltaEOK(toGolor(*ref), toGolor(c.Color))
		}
		cost = append(cost, distances)
	}
	assignments := assign.Assign(cost)
	var diagnostics []Diagnostic
	for row, index := range rows {
		tr := &traces[index]
		nearest := 0
		for j, d := range cost[row] {
			if d < cost[row][nearest] {
				nearest = j
			}
		}
		chosen := assignments[row]
		if chosen < 0 {
			chosen = nearest
			diagnostics = append(diagnostics, diagnostic("warn", "reused-candidate", Match, tr.Name, "", "too few distinct candidates"))
		}
		tr.Candidate = chosen
		tr.Distance = cost[row][chosen]
		if chosen != nearest {
			diagnostics = append(diagnostics, diagnostic("info", "displaced", Match, tr.Name, "", "nearest candidate assigned to another slot"))
		}
		if tr.Distance > 0.12 {
			diagnostics = append(diagnostics, diagnostic("warn", "far-match", Match, tr.Name, "", "candidate is far from reference"))
		}
	}
	return traces, diagnostics
}

// OKLCH returns lightness, chroma and hue in degrees, so front ends can show a trace.
func (c Color) OKLCH() (l, ch, h float64) {
	v := toLCH(c)
	return v.L, v.C, v.H
}
