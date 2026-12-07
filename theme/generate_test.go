package theme

import (
	"context"
	"image"
	"image/color"
	"math"
	"reflect"
	"testing"

	"github.com/0mega24/golor/v2/contrast"
	"github.com/0mega24/golor/v2/convert"
)

func flatImage() image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, 4, 4))
	for y := range 4 {
		for x := range 4 {
			img.SetNRGBA(x, y, color.NRGBA{90, 110, 130, 255})
		}
	}
	return img
}

func stageOf(t *testing.T, tr SlotTrace, stage Stage, mode Mode) Color {
	t.Helper()
	for _, s := range tr.Stages {
		if s.Stage == stage && s.Mode == mode {
			return s.Color
		}
	}
	t.Fatalf("missing %s/%s in %s", stage, mode, tr.Name)
	return Color{}
}

func traceOf(t *testing.T, th Theme, name string) SlotTrace {
	t.Helper()
	for _, tr := range th.Trace {
		if tr.Name == name {
			return tr
		}
	}
	t.Fatalf("missing trace %s", name)
	return SlotTrace{}
}

func hasCode(ds []Diagnostic, code, slot string, mode Mode) bool {
	for _, d := range ds {
		if d.Code == code && (slot == "" || d.Slot == slot) && (mode == "" || d.Mode == mode) {
			return true
		}
	}
	return false
}

func TestGenerateStages(t *testing.T) {
	r := testRecipe(t)
	r.Context = Context{ForegroundContrast: 1}
	r.Blanket = Tuning{Lightness: 0.02, Chroma: -0.1, Hue: 5}
	red := r.Slots["red"]
	red.LockHue = new(25.0)
	red.Adjust = Tuning{Lightness: 0.01}
	r.Slots["red"] = red
	r.Colors["accent"] = ExtraSpec{From: "bright_red", Adjust: Tuning{Hue: 15}}
	r.Colors["own"] = ExtraSpec{Reference: new(colorHex(t, "#aabbcc")), Adjust: Tuning{Lightness: -0.05}}
	th, err := Generate(context.Background(), flatImage(), r)
	if err != nil {
		t.Fatal(err)
	}
	if len(th.Candidates) != 1 || len(th.Kept) != 1 || len(th.Trace) != 20 {
		t.Fatalf("Generate sizes: %+v", th)
	}
	for _, tr := range th.Trace {
		for _, stage := range []Stage{Extract, Filter, Match, Pull, Blanket, PerSlot, Relate} {
			stageOf(t, tr, stage, "")
		}
		for _, mode := range []Mode{Dark, Light} {
			stageOf(t, tr, ContextStage, mode)
			stageOf(t, tr, Pin, mode)
		}
	}
	tr := traceOf(t, th, "red")
	pulled := pullColor(toLCH(th.Kept[0].Color), toLCH(*red.Reference), 0.5, 0.5)
	// This blue-grey candidate pulls red past magenta; the guard stops one degree inside.
	own := toLCH(*red.Reference).H
	magenta := toLCH(*r.Slots["magenta"].Reference).H
	pulled.H = wrapHue(own - wrapHue(own-magenta)/2 + 1)
	if got := stageOf(t, tr, Pull, ""); got != fromLCH(pulled) {
		t.Fatalf("pull stage = %v", got)
	}
	blanket := tuneColor(pulled, r.Blanket)
	if got := stageOf(t, tr, Blanket, ""); got != fromLCH(blanket) {
		t.Fatalf("blanket stage = %v", got)
	}
	normal := adjustSlot(blanket, red)
	if got := stageOf(t, tr, PerSlot, ""); got != fromLCH(normal) {
		t.Fatalf("per-slot stage = %v", got)
	}
	bright := stageOf(t, traceOf(t, th, "bright_red"), Relate, "")
	if bright != fromLCH(tuneColor(normal, r.Brights)) {
		t.Fatalf("bright = %v", bright)
	}
	if th.Dark.Colors["accent"] != fromLCH(tuneColor(tuneColor(normal, r.Brights), r.Colors["accent"].Adjust)) {
		t.Fatalf("extra = %v", th.Dark.Colors["accent"])
	}
	if th.Light.Background != th.Dark.Foreground || th.Light.Foreground != th.Dark.Background {
		t.Fatal("light does not swap bg/fg")
	}
	if th.Dark.Tones[0] != th.Dark.Background || th.Dark.Tones[7] != th.Dark.Foreground {
		t.Fatal("tone endpoints")
	}
	bg, fg := convert.ToOKLab(toGolor(th.Dark.Background)), convert.ToOKLab(toGolor(th.Dark.Foreground))
	step := convert.OKLCH{L: bg.L + (fg.L-bg.L)*3/7}
	a, b := bg.A+(fg.A-bg.A)*3/7, bg.B+(fg.B-bg.B)*3/7
	step.C = mathHypot(a, b)
	step.H = mathAngle(a, b)
	if th.Dark.Tones[3] != fromLCH(step) {
		t.Fatal("tones do not interpolate OKLab")
	}
	if !hasCode(th.Diagnostics, "reused-candidate", "", "") {
		t.Fatal("missing reuse diagnostic")
	}
	original := *r.Slots["red"].Reference
	*r.Slots["red"].Reference = Color{}
	if *tr.Reference != original {
		t.Fatal("trace aliases recipe reference")
	}
	variant := th.Variant(Dark)
	variant.Colors["accent"] = Color{}
	if variant.Colors["accent"] == th.Dark.Colors["accent"] {
		t.Fatal("Variant aliases colors")
	}
	if !reflect.DeepEqual(th.Variant(Light), th.Light) {
		t.Fatal("light variant")
	}
}

func TestIndependentBright(t *testing.T) {
	r := testRecipe(t)
	r.Context = Context{ForegroundContrast: 1}
	r.Slots["bright_red"] = SlotSpec{Reference: new(colorHex(t, "#336699")), Strength: new(1.0)}
	r.Pairing.TonePull = 1
	th, err := Generate(context.Background(), flatImage(), r)
	if err != nil {
		t.Fatal(err)
	}
	tr := traceOf(t, th, "bright_red")
	if tr.Candidate != 0 || tr.Reference == nil || stageOf(t, tr, Relate, "") != colorHex(t, "#336699") {
		t.Fatal("independent bright was derived")
	}
}

func TestBrightAdjustAfterBrights(t *testing.T) {
	r := testRecipe(t)
	red := r.Slots["red"]
	red.LockLightness = new(0.8)
	red.LockChroma = new(0.0)
	r.Slots["red"] = red
	r.Brights.Lightness = 0.4
	r.Slots["bright_red"] = SlotSpec{Adjust: Tuning{Lightness: -0.2}}
	th, err := Generate(context.Background(), flatImage(), r)
	if err != nil {
		t.Fatal(err)
	}
	// Brights clamps 0.8 + 0.4 to 1 before the slot subtracts 0.2.
	want := fromLCH(convert.OKLCH{L: 0.8})
	got := stageOf(t, traceOf(t, th, "bright_red"), Relate, "")
	if got != want {
		t.Fatalf("bright_red relate = %s, want %s (Brights before Adjust)", got.Hex(), want.Hex())
	}
}

func TestContextFit(t *testing.T) {
	bg := Color{0, 0, 0}
	c := colorHex(t, "#555555")
	fitted, shift := fitContrast(c, bg, 4.5)
	if shift <= 0 || contrast.Ratio(toGolor(fitted), toGolor(bg)) < 4.5 {
		t.Fatalf("fit = %v, shift %g", fitted, shift)
	}
	fitted, shift = fitContrast(c, bg, 0)
	if fitted != c || shift != 0 {
		t.Fatal("disabled contrast moved color")
	}
	fitted, _ = fitContrast(Color{}, colorHex(t, "#777777"), 21)
	if contrast.Ratio(toGolor(fitted), toGolor(colorHex(t, "#777777"))) >= 21 {
		t.Fatal("impossible contrast reported met")
	}
}

func TestContextPairKeepsFittingDirections(t *testing.T) {
	input := make([]Color, 18)
	input[16] = colorHex(t, "#777777")
	input[1] = colorHex(t, "#666666")
	input[9] = colorHex(t, "#888888")
	source := make([]convert.OKLCH, len(input))
	for i, c := range input {
		source[i] = toLCH(c)
	}
	output, _ := applyContext(input, source, Context{ANSIContrast: 3}, Dark)
	for _, i := range []int{1, 9} {
		if ratio := colorRatio(output[i], input[16]); ratio < 3 {
			t.Errorf("%s contrast = %g (%s), want >=3", SlotNames[i], ratio, output[i].Hex())
		}
		shift := toLCH(output[i]).L - source[i].L
		if i == 1 && shift >= 0 || i == 9 && shift <= 0 {
			t.Errorf("%s lightness shift = %g, want away from background", SlotNames[i], shift)
		}
	}
}

// CLIs draw secondary text in white, so on a light background white and bright_white must stay
// readable; only black in dark mode is free to sit near the background.
func TestLightWhitesMeetContrast(t *testing.T) {
	input := make([]Color, 18)
	input[16] = colorHex(t, "#e4dfe9")
	input[0] = colorHex(t, "#202028")
	input[7] = colorHex(t, "#e28c5e")
	input[15] = colorHex(t, "#ffac7d")
	source := make([]convert.OKLCH, len(input))
	for i, c := range input {
		source[i] = toLCH(c)
	}
	output, _ := applyContext(input, source, Context{ANSIContrast: 3}, Light)
	for _, i := range []int{7, 15} {
		if ratio := colorRatio(output[i], input[16]); ratio < 3 {
			t.Errorf("%s contrast = %g (%s), want >=3", SlotNames[i], ratio, output[i].Hex())
		}
	}
	input[16] = colorHex(t, "#1f1e20")
	output, _ = applyContext(input, source, Context{ANSIContrast: 3}, Dark)
	if output[0] != input[0] {
		t.Errorf("dark black moved to %s, want it exempt", output[0].Hex())
	}
}

func TestContrastFallsBackToOppositeEndpoint(t *testing.T) {
	c := colorHex(t, "#f9f1dd")
	bg := colorHex(t, "#e0e0e0")
	got, shift := fitContrast(c, bg, 3)
	if ratio := colorRatio(got, bg); ratio < 3 {
		t.Errorf("fitContrast = %s, contrast %g, want >=3", got.Hex(), ratio)
	}
	if shift >= 0 || toLCH(got).L >= toLCH(c).L {
		t.Errorf("fitContrast = %s, shift %g, want darker", got.Hex(), shift)
	}
}

func TestContextAndPins(t *testing.T) {
	r := testRecipe(t)
	r.Pairing = Pairing{1, 1}
	r.Brights = Tuning{Lightness: 0.03}
	for _, name := range SlotNames {
		s := r.Slots[name]
		s.LockLightness = new(0.35)
		r.Slots[name] = s
	}
	bg, fg := r.Slots["background"], r.Slots["foreground"]
	bg.LockLightness = new(0.1)
	fg.LockLightness = new(0.9)
	r.Slots["background"], r.Slots["foreground"] = bg, fg
	th, err := Generate(context.Background(), flatImage(), r)
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []Mode{Dark, Light} {
		sets := th.Variant(mode)
		if contrast.Ratio(toGolor(sets.Foreground), toGolor(sets.Background)) < 4.5 {
			t.Fatal("foreground contrast")
		}
		for i, name := range SlotNames[:16] {
			exempt := mode == Dark && i == 0 || mode == Light && (i == 7 || i == 15)
			before := stageOf(t, traceOf(t, th, name), Relate, "")
			if exempt {
				if sets.ANSI[i] != before {
					t.Fatalf("%s %s exemption moved", mode, name)
				}
				continue
			}
			if contrast.Ratio(toGolor(sets.ANSI[i]), toGolor(sets.Background)) < 3 {
				t.Fatalf("%s %s contrast failed", mode, name)
			}
		}
	}
	normal, bright := traceOf(t, th, "red"), traceOf(t, th, "bright_red")
	delta := toLCH(stageOf(t, normal, ContextStage, Dark)).L - toLCH(stageOf(t, normal, Relate, "")).L
	brightDelta := toLCH(stageOf(t, bright, ContextStage, Dark)).L - toLCH(stageOf(t, bright, Relate, "")).L
	if delta <= 0 {
		t.Fatal("normal did not move")
	}
	near(t, delta, brightDelta, 0.006)
	if !hasCode(th.Diagnostics, "contrast-adjusted", "red", Dark) {
		t.Fatal("missing adjustment diagnostic")
	}
	red := r.Slots["red"]
	red.Pin = new(Color{})
	r.Slots["red"] = red
	r.Colors["pinned"] = ExtraSpec{From: "red", Pin: new(Color{1, 2, 3})}
	th, err = Generate(context.Background(), flatImage(), r)
	if err != nil {
		t.Fatal(err)
	}
	if th.Dark.ANSI[1] != (Color{}) || th.Dark.Colors["pinned"] != (Color{1, 2, 3}) {
		t.Fatal("pin not exact")
	}
	if !hasCode(th.Diagnostics, "pin-contrast", "red", Dark) {
		t.Fatal("missing pin contrast diagnostic")
	}
}

func TestContextDiagnostics(t *testing.T) {
	r := testRecipe(t)
	r.Context = Context{21, 21, 1}
	th, err := Generate(context.Background(), flatImage(), r)
	if err != nil {
		t.Fatal(err)
	}
	if !hasCode(th.Diagnostics, "contrast-unmet", "foreground", "") || !hasCode(th.Diagnostics, "indistinct", "", "") {
		t.Fatalf("missing context diagnostics %v", th.Diagnostics)
	}
}

func mathHypot(a, b float64) float64 { return math.Hypot(a, b) }
func mathAngle(a, b float64) float64 { return math.Atan2(b, a) * 180 / math.Pi }

func TestContrastMovesAwayFromBackground(t *testing.T) {
	bg := colorHex(t, "#666666")
	c := colorHex(t, "#555555")
	got, shift := fitContrast(c, bg, 3)
	if shift >= 0 || toLCH(got).L >= toLCH(c).L {
		t.Fatalf("fitContrast moved towards and across background: %s, shift %g", got.Hex(), shift)
	}
	if colorRatio(got, bg) < 3 {
		t.Fatalf("contrast = %g, want >=3", colorRatio(got, bg))
	}
}
