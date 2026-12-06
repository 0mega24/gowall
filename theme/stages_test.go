package theme

import (
	"context"
	"errors"
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/0mega24/golor/v2/convert"
)

func near(t *testing.T, got, want, tolerance float64) {
	t.Helper()
	if math.Abs(got-want) > tolerance {
		t.Fatalf("got %g, want %g ± %g", got, want, tolerance)
	}
}
func hueDistance(a, b float64) float64 { return math.Abs(math.Mod(a-b+540, 360) - 180) }

func TestExtract(t *testing.T) {
	img := image.NewNRGBA(image.Rect(7, 9, 207, 129))
	for y := 9; y < 129; y++ {
		for x := 7; x < 207; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: 200, A: 255})
		}
	}
	p := Defaults().Process
	p.SampleSize = 20
	sampled := sampleImage(img, p.SampleSize)
	if sampled.Bounds().Dx() != 20 || sampled.Bounds().Dy() != 12 {
		t.Fatalf("sample bounds %v", sampled.Bounds())
	}
	if sampleImage(img, 0) != img {
		t.Fatal("disabled sampling changed image")
	}
	for _, algorithm := range []string{"kmeans", "mediancut", "octree"} {
		p.Algorithm = algorithm
		c, err := extractCandidates(img, p)
		if err != nil {
			t.Fatal(err)
		}
		if len(c) != 1 || c[0] != (Candidate{Color{200, 0, 0}, 1}) {
			t.Fatalf("%s extracted %v", algorithm, c)
		}
	}
	if _, err := extractCandidates(image.NewNRGBA(image.Rect(0, 0, 2, 2)), p); err == nil {
		t.Fatal("transparent image accepted")
	}
	if _, err := extractCandidates(nil, p); err == nil {
		t.Fatal("nil image accepted")
	}
}

func TestFilter(t *testing.T) {
	input := []Candidate{{Color{255, 0, 0}, 0.1}, {Color{0, 0, 255}, 0.3}, {Color{254, 0, 0}, 0.6}}
	got := filterCandidates(input, 0.02)
	if len(got) != 2 || got[0].Color != input[2].Color || got[1].Color != input[1].Color {
		t.Fatalf("filter = %v", got)
	}
	near(t, got[0].Share, 0.7, 1e-12)
	if input[0].Share != 0.1 {
		t.Fatal("filter changed input")
	}
}

func TestPull(t *testing.T) {
	c := convert.OKLCH{L: 0.4, C: 0.1, H: 350}
	ref := convert.OKLCH{L: 0.8, C: 0.2, H: 10}
	if got := pullColor(c, ref, 0, 0.5); got != c {
		t.Fatalf("zero pull = %v", got)
	}
	if got := pullColor(c, ref, 1, 1); got != ref {
		t.Fatalf("full pull = %v", got)
	}
	got := pullColor(c, ref, 0.5, 0.5)
	near(t, got.L, 0.5, 1e-12)
	near(t, got.C, 0.125, 1e-12)
	near(t, hueDistance(got.H, 0), 0, 1e-12)
	c.C = 0.01
	got = pullColor(c, ref, 0, 0.5)
	near(t, got.H, ref.H, 1e-12)
}

func TestTuningAndLocks(t *testing.T) {
	got := tuneColor(convert.OKLCH{L: 0.5, C: 0.1, H: 350}, Tuning{0.1, -0.2, 30})
	near(t, got.L, 0.6, 1e-12)
	near(t, got.C, 0.08, 1e-12)
	near(t, got.H, 20, 1e-12)
	got = adjustSlot(got, SlotSpec{Adjust: Tuning{Lightness: 0.1}, LockLightness: new(0.3), LockChroma: new(0.05), LockHue: new(200.0)})
	if got != (convert.OKLCH{L: 0.3, C: 0.05, H: 200}) {
		t.Fatalf("locks = %v", got)
	}
}

func TestMatch(t *testing.T) {
	r := testRecipe(t)
	r.Colors["accent"] = ExtraSpec{Reference: new(Color{255, 0, 255})}
	kept := []Candidate{{Color{0, 0, 0}, 1}}
	traces, diagnostics := matchSlots(kept, r)
	if len(traces) != 19 {
		t.Fatalf("traces = %d", len(traces))
	}
	reused, far, displaced := 0, 0, 0
	for _, d := range diagnostics {
		switch d.Code {
		case "reused-candidate":
			reused++
		case "far-match":
			far++
		case "displaced":
			displaced++
		}
	}
	if reused != 10 || far == 0 || displaced != 0 {
		t.Fatalf("diagnostics = %v", diagnostics)
	}
	for _, tr := range traces {
		if tr.Reference != nil && tr.Candidate != 0 {
			t.Fatalf("candidate = %d", tr.Candidate)
		}
	}
	r = testRecipe(t)
	candidates := make([]Candidate, 10)
	names := append(append([]string{}, SlotNames[:8]...), SlotNames[16:]...)
	for i, n := range names {
		candidates[i] = Candidate{*r.Slots[n].Reference, 0.1}
	}
	traces, _ = matchSlots(candidates, r)
	seen := map[int]bool{}
	for _, tr := range traces {
		if tr.Reference != nil {
			if seen[tr.Candidate] {
				t.Fatal("reused despite enough candidates")
			}
			seen[tr.Candidate] = true
			near(t, tr.Distance, 0, 1e-9)
		}
	}
}

// A cancelled context must stop even when the recipe is valid.
func TestCancelledGenerate(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := Generate(ctx, image.NewNRGBA(image.Rect(0, 0, 2, 2)), testRecipe(t))
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Generate = %v", err)
	}
}
