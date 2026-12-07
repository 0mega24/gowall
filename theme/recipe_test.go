package theme

import (
	"math"
	"strings"
	"testing"
)

func colorHex(t *testing.T, s string) Color {
	t.Helper()
	c, err := ParseColor(s)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func testRecipe(t *testing.T) Recipe {
	t.Helper()
	r := Defaults()
	refs := []string{"#282a2e", "#c87b7b", "#9fb890", "#d8c38a", "#81a2be", "#b294bb", "#8abeb7", "#c5c8c6", "#1d1f21", "#e0e0e0"}
	for i, name := range append(append([]string{}, SlotNames[:8]...), SlotNames[16:]...) {
		c := colorHex(t, refs[i])
		r.Slots[name] = SlotSpec{Reference: &c}
	}
	return r
}

func TestColorText(t *testing.T) {
	c, err := ParseColor("#aB12EF")
	if err != nil {
		t.Fatal(err)
	}
	if c != (Color{171, 18, 239}) || c.Hex() != "#ab12ef" {
		t.Fatalf("ParseColor = %v", c)
	}
	text, err := c.MarshalText()
	if err != nil {
		t.Fatal(err)
	}
	var round Color
	if err := round.UnmarshalText(text); err != nil {
		t.Fatal(err)
	}
	if round != c {
		t.Fatalf("text round trip = %v, want %v", round, c)
	}
	for _, s := range []string{"", "abcdef", "#abc", "#abcdefgh", "#gg0000", " #aabbcc"} {
		if _, err := ParseColor(s); err == nil {
			t.Errorf("ParseColor(%q) succeeded", s)
		}
	}
	if err := round.UnmarshalText([]byte("bad")); err == nil || round != c {
		t.Fatal("invalid text must return error without changing color")
	}
}

func TestDefaults(t *testing.T) {
	r := Defaults()
	if r.Process != (Process{"kmeans", 24, 1, 32, 512, 0.04}) || r.Pairing != (Pairing{0.5, 0.5}) || r.Brights != (Tuning{Lightness: 0.10}) || r.Context != (Context{4.5, 3, 0.05}) {
		t.Fatalf("Defaults = %+v", r)
	}
	if len(r.Slots) != 0 || len(r.Colors) != 0 {
		t.Fatal("defaults contain references")
	}
	if err := testRecipe(t).Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestValidate(t *testing.T) {
	for _, tt := range []struct {
		name, field string
		change      func(*Recipe)
	}{
		{"missing", "slots.red.reference", func(r *Recipe) { delete(r.Slots, "red") }},
		{"algorithm", "process.algorithm", func(r *Recipe) { r.Process.Algorithm = "bad" }},
		{"count", "process.candidates", func(r *Recipe) { r.Process.Candidates = 0 }},
		{"iterations", "process.max_iterations", func(r *Recipe) { r.Process.MaxIterations = 0 }},
		{"sample", "process.sample_size", func(r *Recipe) { r.Process.SampleSize = -1 }},
		{"merge", "process.merge_distance", func(r *Recipe) { r.Process.MergeDistance = -1 }},
		{"strength", "pairing.strength", func(r *Recipe) { r.Pairing.Strength = 2 }},
		{"tone", "pairing.tone_pull", func(r *Recipe) { r.Pairing.TonePull = math.NaN() }},
		{"contrast", "context.foreground_contrast", func(r *Recipe) { r.Context.ForegroundContrast = 22 }},
		{"ansi", "context.ansi_contrast", func(r *Recipe) { r.Context.ANSIContrast = -1 }},
		{"distinct", "context.min_distinct", func(r *Recipe) { r.Context.MinDistinct = -1 }},
		{"blanket", "blanket.lightness", func(r *Recipe) { r.Blanket.Lightness = 2 }},
		{"brights", "brights.chroma", func(r *Recipe) { r.Brights.Chroma = -2 }},
		{"unknown", "slots.typo", func(r *Recipe) { r.Slots["typo"] = SlotSpec{} }},
		{"lock", "slots.red.lock_hue", func(r *Recipe) { s := r.Slots["red"]; s.LockHue = new(361.0); r.Slots["red"] = s }},
		{"slot strength", "slots.red.strength", func(r *Recipe) { s := r.Slots["red"]; s.Strength = new(-0.1); r.Slots["red"] = s }},
		{"slot adjust", "slots.red.adjust.hue", func(r *Recipe) { s := r.Slots["red"]; s.Adjust.Hue = math.Inf(1); r.Slots["red"] = s }},
		{"extra from", "colors.accent.from", func(r *Recipe) { r.Colors["accent"] = ExtraSpec{From: "missing"} }},
		{"extra source", "colors.accent", func(r *Recipe) { r.Colors["accent"] = ExtraSpec{} }},
		{"extra both", "colors.accent", func(r *Recipe) { r.Colors["accent"] = ExtraSpec{From: "red", Reference: new(Color{})} }},
		{"extra name", "colors.red", func(r *Recipe) { r.Colors["red"] = ExtraSpec{From: "red"} }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := testRecipe(t)
			tt.change(&r)
			err := r.Validate()
			if err == nil || !strings.Contains(err.Error(), tt.field) {
				t.Fatalf("Validate = %v, want field %s", err, tt.field)
			}
		})
	}
	r := testRecipe(t)
	r.Process.SampleSize = 0
	r.Context.ANSIContrast = 0
	r.Colors["accent"] = ExtraSpec{From: "bright_red"}
	if err := r.Validate(); err != nil {
		t.Fatal(err)
	}
}
