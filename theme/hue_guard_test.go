package theme

import (
	"context"
	"image"
	"testing"

	"github.com/0mega24/golor/v2/convert"
)

func TestPullHueGuardBrownToMagenta(t *testing.T) {
	r := testRecipe(t)
	candidate := fromLCH(convert.OKLCH{L: 0.7, C: 0.1, H: 66})
	reference := fromLCH(convert.OKLCH{L: 0.7, C: 0.1, H: 318})
	red := fromLCH(convert.OKLCH{L: 0.7, C: 0.1, H: 20})
	r.Slots["magenta"] = SlotSpec{Reference: &reference}
	r.Slots["red"] = SlotSpec{Reference: &red}
	r.Colors["accent"] = ExtraSpec{Reference: &reference}
	r.Slots["bright_magenta"] = SlotSpec{Reference: &reference}
	img := image.NewUniform(toGolor(candidate))
	r.Process.SampleSize = 1
	th, err := Generate(context.Background(), img, r)
	if err != nil {
		t.Fatal(err)
	}
	own, neighbor := toLCH(reference).H, toLCH(red).H
	unguarded := pullColor(toLCH(candidate), toLCH(reference), 0.5, 0.5)
	if hueDistance(unguarded.H, neighbor) >= hueDistance(unguarded.H, own) {
		t.Fatalf("fixture does not cross towards red: hue %g", unguarded.H)
	}
	want := wrapHue(own + wrapHue(neighbor-own)/2 - 1)
	for _, name := range []string{"magenta", "bright_magenta", "accent"} {
		got := toLCH(stageOf(t, traceOf(t, th, name), Pull, "")).H
		if hueDistance(got, want) > 0.8 {
			t.Errorf("%s pull hue = %.2f, want clamp %.2f (unguarded %.2f)", name, got, want, unguarded.H)
		}
		if !hasCode(th.Diagnostics, "hue-guard", name, "") {
			t.Errorf("missing hue-guard for %s", name)
		}
	}
}

func TestHueSector(t *testing.T) {
	for _, tt := range []struct {
		name      string
		hue, want float64
		changed   bool
	}{
		{"upper wrap", 12, 348, true},
		{"lower", 260, 282, true},
		{"inside", 320, 320, false},
		{"opposite uses positive delta", 138, 348, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			c := convert.OKLCH{L: 0.6, C: 0.1, H: tt.hue}
			got, changed := guardHue(c, 318, []float64{20, 90, 134, 186, 244, 318})
			if got.L != c.L || got.C != c.C || hueDistance(got.H, tt.want) > 1e-9 || changed != tt.changed {
				t.Fatalf("guardHue = %v, %v; want hue %g, %v", got, changed, tt.want, tt.changed)
			}
		})
	}
}

func TestHueGuardNarrowSectorKeepsReference(t *testing.T) {
	ref := toLCH(colorHex(t, "#ff0000"))
	references := []float64{ref.H, toLCH(colorHex(t, "#ff0100")).H, toLCH(colorHex(t, "#ff0001")).H}
	got, changed := guardHue(ref, ref.H, references)
	if got != ref || changed {
		t.Fatalf("guardHue = %v, %v; want unchanged %v, false", got, changed, ref)
	}
}

func TestHueGuardLeavesUserTuning(t *testing.T) {
	for _, tt := range []struct {
		name   string
		change func(*Recipe)
		stage  Stage
		mode   Mode
		want   float64
	}{
		{"blanket", func(r *Recipe) { r.Blanket.Hue = 60 }, Blanket, "", 48},
		{"adjust", func(r *Recipe) { s := r.Slots["magenta"]; s.Adjust.Hue = 60; r.Slots["magenta"] = s }, PerSlot, "", 48},
		{"lock", func(r *Recipe) { s := r.Slots["magenta"]; s.LockHue = new(20.0); r.Slots["magenta"] = s }, PerSlot, "", 20},
		{"pin", func(r *Recipe) {
			s := r.Slots["magenta"]
			s.Pin = new(fromLCH(convert.OKLCH{L: 0.7, C: 0.1, H: 20}))
			r.Slots["magenta"] = s
		}, Pin, Dark, 20},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := testRecipe(t)
			r.Slots["magenta"] = SlotSpec{Reference: new(fromLCH(convert.OKLCH{L: 0.7, C: 0.1, H: 318}))}
			r.Slots["red"] = SlotSpec{Reference: new(fromLCH(convert.OKLCH{L: 0.7, C: 0.1, H: 20}))}
			r.Colors["neutral"] = ExtraSpec{Reference: new(Color{128, 128, 128})}
			tt.change(&r)
			r.Process.SampleSize = 1
			th, err := Generate(context.Background(), image.NewUniform(toGolor(fromLCH(convert.OKLCH{L: 0.7, C: 0.1, H: 66}))), r)
			if err != nil {
				t.Fatal(err)
			}
			if !hasCode(th.Diagnostics, "hue-guard", "magenta", "") {
				t.Fatal("missing pull guard")
			}
			if hasCode(th.Diagnostics, "hue-guard", "neutral", "") {
				t.Fatal("achromatic extra was guarded")
			}
			got := toLCH(stageOf(t, traceOf(t, th, "magenta"), tt.stage, tt.mode)).H
			if hueDistance(got, tt.want) > 1 {
				t.Fatalf("user tuning hue = %.2f, want %.2f", got, tt.want)
			}
			for _, d := range th.Diagnostics {
				if d.Code == "hue-guard" && (d.Severity != "warn" || d.Stage != Pull || d.Mode != "") {
					t.Fatalf("guard diagnostic = %+v", d)
				}
			}
		})
	}
}

func TestContextKeepsGuardedHue(t *testing.T) {
	r := testRecipe(t)
	th, err := Generate(context.Background(), landscape(t, "dusk"), r)
	if err != nil {
		t.Fatal(err)
	}
	tr := traceOf(t, th, "blue")
	own := toLCH(*r.Slots["blue"].Reference).H
	neighbor := toLCH(*r.Slots["magenta"].Reference).H
	before := toLCH(stageOf(t, tr, Relate, "")).H
	if hueDistance(before, own) >= hueDistance(before, neighbor) {
		t.Fatalf("fixture is outside sector before context: %g", before)
	}
	after := toLCH(stageOf(t, tr, ContextStage, Light)).H
	if hueDistance(after, own) >= hueDistance(after, neighbor) {
		t.Fatalf("context crossed the guarded boundary: hue %.2f before, %.2f after", before, after)
	}
}
