package theme

import (
	"math"

	"github.com/0mega24/golor/v2/convert"
)

func chromaticReferenceHues(r Recipe) []float64 {
	hues := make([]float64, 0, 6)
	for _, name := range SlotNames[1:7] {
		ref := toLCH(*r.Slots[name].Reference)
		if ref.C >= 0.02 {
			hues = append(hues, ref.H)
		}
	}
	return hues
}

func guardHue(c convert.OKLCH, own float64, references []float64) (convert.OKLCH, bool) {
	low, high := 360.0, 360.0
	found := false
	for _, hue := range references {
		distance := wrapHue(hue - own)
		if distance == 0 {
			continue
		}
		low = math.Min(low, 360-distance)
		high = math.Min(high, distance)
		found = true
	}
	if !found {
		return c, false
	}
	delta := wrapHue(c.H - own)
	if delta > 180 {
		delta -= 360
	}
	lowHalf, highHalf := low/2, high/2
	guarded := math.Max(-lowHalf+math.Min(1, lowHalf/2), math.Min(highHalf-math.Min(1, highHalf/2), delta))
	if guarded == delta {
		return c, false
	}
	c.H = wrapHue(own + guarded)
	return c, true
}
