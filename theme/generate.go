package theme

import (
	"context"
	"fmt"
	"image"
	"math"
	"slices"

	"github.com/0mega24/golor/v2/convert"
)

func Generate(ctx context.Context, img image.Image, r Recipe) (Theme, error) {
	if err := ctx.Err(); err != nil {
		return Theme{}, err
	}
	if err := r.Validate(); err != nil {
		return Theme{}, fmt.Errorf("recipe: %w", err)
	}
	var result Theme
	var err error
	result.Candidates, err = extractCandidates(img, r.Process)
	if err != nil {
		return Theme{}, err
	}
	if err = ctx.Err(); err != nil {
		return Theme{}, err
	}
	result.Kept = filterCandidates(result.Candidates, r.Process.MergeDistance)
	if err = ctx.Err(); err != nil {
		return Theme{}, err
	}
	result.Trace, result.Diagnostics = matchSlots(result.Kept, r)
	values := make([]convert.OKLCH, len(result.Trace))
	referenceHues := chromaticReferenceHues(r)
	for i := range result.Trace {
		tr := &result.Trace[i]
		if tr.Reference == nil {
			continue
		}
		c := result.Kept[tr.Candidate].Color
		values[i] = toLCH(c)
		for _, stage := range []Stage{Extract, Filter, Match} {
			tr.Stages = append(tr.Stages, StageColor{Stage: stage, Color: c})
		}
	}
	for _, stage := range []Stage{Pull, Blanket, PerSlot, Relate} {
		if err = ctx.Err(); err != nil {
			return Theme{}, err
		}
		for i := range result.Trace {
			tr := &result.Trace[i]
			if tr.Reference == nil {
				continue
			}
			spec := r.Slots[tr.Name]
			if tr.Extra {
				extra := r.Colors[tr.Name]
				spec = SlotSpec{Reference: extra.Reference, Strength: extra.Strength, Adjust: extra.Adjust, Pin: extra.Pin}
			}
			switch stage {
			case Pull:
				strength := r.Pairing.Strength
				if spec.Strength != nil {
					strength = *spec.Strength
				}
				reference := toLCH(*tr.Reference)
				values[i] = pullColor(values[i], reference, strength, r.Pairing.TonePull)
				hueSlot := i < 16 && i%8 >= 1 && i%8 <= 6
				if hueSlot || (tr.Extra && reference.C >= 0.02) {
					var guarded bool
					values[i], guarded = guardHue(values[i], reference.H, referenceHues)
					if guarded {
						result.Diagnostics = append(result.Diagnostics, diagnostic("info", "hue-guard", Pull, tr.Name, "", "hue clamped inside its reference sector"))
					}
				}
			case Blanket:
				values[i] = tuneColor(values[i], r.Blanket)
			case PerSlot:
				values[i] = adjustSlot(values[i], spec)
			}
			tr.Stages = append(tr.Stages, StageColor{Stage: stage, Color: fromLCH(values[i])})
		}
		if stage == Relate {
			// Derivations use their source before context and pins, in both variants.
			for i := 8; i < 16; i++ {
				if result.Trace[i].Reference != nil {
					continue
				}
				values[i] = adjustSlot(tuneColor(values[i-8], r.Brights), r.Slots[SlotNames[i]])
				inheritTrace(&result.Trace[i], result.Trace[i-8], values[i])
			}
			for i := len(SlotNames); i < len(result.Trace); i++ {
				tr := &result.Trace[i]
				extra := r.Colors[tr.Name]
				if extra.From == "" {
					continue
				}
				source := slices.Index(SlotNames, extra.From)
				values[i] = tuneColor(values[source], extra.Adjust)
				inheritTrace(tr, result.Trace[source], values[i])
			}
		}
	}
	if err = ctx.Err(); err != nil {
		return Theme{}, err
	}
	dark := make([]Color, len(values))
	for i, c := range values {
		dark[i] = fromLCH(c)
	}
	light := slices.Clone(dark)
	light[16], light[17] = light[17], light[16]
	// Keep hue and chroma from the pipeline rather than reconstructing rounded trace colors.
	lightValues := slices.Clone(values)
	lightValues[16], lightValues[17] = lightValues[17], lightValues[16]
	for _, variant := range []struct {
		mode   Mode
		colors []Color
		values []convert.OKLCH
	}{{Dark, dark, values}, {Light, light, lightValues}} {
		colors, ds := applyContext(variant.colors, variant.values, r.Context, variant.mode)
		result.Diagnostics = append(result.Diagnostics, ds...)
		for i, c := range colors {
			result.Trace[i].Stages = append(result.Trace[i].Stages, StageColor{ContextStage, variant.mode, c})
		}
		if variant.mode == Dark {
			dark = colors
		} else {
			light = colors
		}
	}
	if err = ctx.Err(); err != nil {
		return Theme{}, err
	}
	for _, variant := range []struct {
		mode   Mode
		colors []Color
	}{{Dark, dark}, {Light, light}} {
		colors := variant.colors
		for i, tr := range result.Trace {
			pin := r.Slots[tr.Name].Pin
			if tr.Extra {
				pin = r.Colors[tr.Name].Pin
			}
			if pin != nil {
				colors[i] = *pin
			}
		}
		for i, tr := range result.Trace {
			pin := r.Slots[tr.Name].Pin
			if tr.Extra {
				pin = r.Colors[tr.Name].Pin
			}
			if pin != nil {
				target := r.Context.ANSIContrast
				against := colors[16]
				if i == 16 {
					target = r.Context.ForegroundContrast
					against = colors[17]
				}
				if i == 17 {
					target = r.Context.ForegroundContrast
				}
				if (i >= 18 || !contrastExempt(i, variant.mode)) && colorRatio(colors[i], against) < target {
					result.Diagnostics = append(result.Diagnostics, diagnostic("warn", "pin-contrast", Pin, tr.Name, variant.mode, "exact pin is below the contrast target"))
				}
			}
			result.Trace[i].Stages = append(result.Trace[i].Stages, StageColor{Pin, variant.mode, colors[i]})
		}
		sets := makeSets(colors, result.Trace)
		if variant.mode == Dark {
			result.Dark = sets
		} else {
			result.Light = sets
		}
	}
	if err = ctx.Err(); err != nil {
		return Theme{}, err
	}
	return result, nil
}

func inheritTrace(dst *SlotTrace, source SlotTrace, value convert.OKLCH) {
	dst.Stages = make([]StageColor, 0, len(source.Stages))
	for _, s := range source.Stages {
		if s.Stage != Relate {
			dst.Stages = append(dst.Stages, s)
		}
	}
	dst.Stages = append(dst.Stages, StageColor{Stage: Relate, Color: fromLCH(value)})
}

func makeSets(colors []Color, traces []SlotTrace) Sets {
	s := Sets{Background: colors[16], Foreground: colors[17], Colors: make(map[string]Color, len(colors)-18)}
	copy(s.ANSI[:], colors[:16])
	for i := 18; i < len(colors); i++ {
		s.Colors[traces[i].Name] = colors[i]
	}
	bg, fg := convert.ToOKLab(toGolor(s.Background)), convert.ToOKLab(toGolor(s.Foreground))
	for i := range s.Tones {
		f := float64(i) / float64(len(s.Tones)-1)
		a, b := bg.A+(fg.A-bg.A)*f, bg.B+(fg.B-bg.B)*f
		s.Tones[i] = fromLCH(convert.OKLCH{L: bg.L + (fg.L-bg.L)*f, C: math.Hypot(a, b), H: math.Atan2(b, a) * 180 / math.Pi})
	}
	s.Tones[0], s.Tones[7] = s.Background, s.Foreground
	return s
}
