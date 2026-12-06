package theme

import (
	"fmt"
	"math"
	"slices"
)

func Defaults() Recipe {
	return Recipe{Process: Process{"kmeans", 24, 1, 32, 512, 0.04}, Pairing: Pairing{0.5, 0.5}, Brights: Tuning{Lightness: 0.10}, Context: Context{4.5, 3, 0.05}, Slots: make(map[string]SlotSpec), Colors: make(map[string]ExtraSpec)}
}

func checkRange(field string, v, low, high float64) error {
	if math.IsNaN(v) || math.IsInf(v, 0) || v < low || v > high {
		return fmt.Errorf("%s: must be in [%g, %g]", field, low, high)
	}
	return nil
}

func checkTuning(field string, t Tuning) error {
	for _, v := range []struct {
		name             string
		value, low, high float64
	}{{"lightness", t.Lightness, -1, 1}, {"chroma", t.Chroma, -1, math.MaxFloat64}, {"hue", t.Hue, -math.MaxFloat64, math.MaxFloat64}} {
		if err := checkRange(field+"."+v.name, v.value, v.low, v.high); err != nil {
			return err
		}
	}
	return nil
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

func (r Recipe) Validate() error {
	if !slices.Contains([]string{"kmeans", "mediancut", "octree"}, r.Process.Algorithm) {
		return fmt.Errorf("process.algorithm: unknown algorithm %q", r.Process.Algorithm)
	}
	for _, v := range []struct {
		name    string
		value   int
		minimum int
	}{{"candidates", r.Process.Candidates, 1}, {"max_iterations", r.Process.MaxIterations, 1}, {"sample_size", r.Process.SampleSize, 0}} {
		if v.value < v.minimum {
			return fmt.Errorf("process.%s: must be >= %d", v.name, v.minimum)
		}
	}
	for _, v := range []struct {
		name             string
		value, low, high float64
	}{
		{"process.merge_distance", r.Process.MergeDistance, 0, math.MaxFloat64},
		{"pairing.strength", r.Pairing.Strength, 0, 1},
		{"pairing.tone_pull", r.Pairing.TonePull, 0, 1},
		{"context.foreground_contrast", r.Context.ForegroundContrast, 1, 21},
		{"context.ansi_contrast", r.Context.ANSIContrast, 0, 21},
		{"context.min_distinct", r.Context.MinDistinct, 0, math.MaxFloat64},
	} {
		if err := checkRange(v.name, v.value, v.low, v.high); err != nil {
			return err
		}
	}
	if err := checkTuning("blanket", r.Blanket); err != nil {
		return err
	}
	if err := checkTuning("brights", r.Brights); err != nil {
		return err
	}
	for i, name := range SlotNames {
		if (i < 8 || i >= 16) && r.Slots[name].Reference == nil {
			return fmt.Errorf("slots.%s.reference: required", name)
		}
	}
	for _, name := range sortedKeys(r.Slots) {
		field := "slots." + name
		s := r.Slots[name]
		if !slices.Contains(SlotNames, name) {
			return fmt.Errorf("%s: unknown slot", field)
		}
		if err := checkTuning(field+".adjust", s.Adjust); err != nil {
			return err
		}
		for _, v := range []struct {
			name  string
			value *float64
			high  float64
		}{{"strength", s.Strength, 1}, {"lock_lightness", s.LockLightness, 1}, {"lock_chroma", s.LockChroma, math.MaxFloat64}, {"lock_hue", s.LockHue, 360}} {
			if v.value != nil {
				if err := checkRange(field+"."+v.name, *v.value, 0, v.high); err != nil {
					return err
				}
			}
		}
	}
	for _, name := range sortedKeys(r.Colors) {
		field := "colors." + name
		s := r.Colors[name]
		if name == "" || slices.Contains(SlotNames, name) {
			return fmt.Errorf("%s: invalid extra name", field)
		}
		if (s.Reference == nil) == (s.From == "") {
			return fmt.Errorf("%s: use either from or reference", field)
		}
		if s.From != "" && !slices.Contains(SlotNames, s.From) {
			return fmt.Errorf("%s.from: unknown slot %q", field, s.From)
		}
		if err := checkTuning(field+".adjust", s.Adjust); err != nil {
			return err
		}
		if s.Strength != nil {
			if err := checkRange(field+".strength", *s.Strength, 0, 1); err != nil {
				return err
			}
		}
	}
	return nil
}
