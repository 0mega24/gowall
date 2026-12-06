package theme

import (
	"context"
	"image"
	"image/color"
	"reflect"
	"testing"
)

func landscape(t *testing.T, name string) image.Image {
	t.Helper()
	var hexes []string
	switch name {
	case "forest":
		hexes = []string{"#45613c", "#71845b", "#68513b", "#9c6560", "#ad945e", "#77838d", "#202522", "#d4d5cc"}
	case "lake":
		hexes = []string{"#456e94", "#558c9f", "#5b9991", "#cfbd97", "#bc827b", "#9d8aab", "#242b30", "#d7d8d2"}
	case "dusk":
		hexes = []string{"#655074", "#927790", "#c38c6d", "#c58d9b", "#272d42", "#e0d9bd", "#37383b", "#b4b0b3"}
	default:
		t.Fatalf("unknown landscape %q", name)
	}
	img := image.NewNRGBA(image.Rect(0, 0, 200, 120))
	for y := range 120 {
		for x := range 200 {
			c := colorHex(t, hexes[x*len(hexes)/200])
			noise := (x*17+y*31)%5 - 2
			channel := func(v uint8) uint8 { return uint8(max(0, min(255, int(v)+noise))) }
			img.SetNRGBA(x, y, color.NRGBA{channel(c.R), channel(c.G), channel(c.B), 255})
		}
	}
	return img
}

func TestSameVibe(t *testing.T) {
	r := testRecipe(t)
	for _, name := range []string{"forest", "lake", "dusk"} {
		t.Run(name, func(t *testing.T) {
			img := landscape(t, name)
			th, err := Generate(context.Background(), img, r)
			if err != nil {
				t.Fatal(err)
			}
			again, err := Generate(context.Background(), img, r)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(th, again) {
				t.Fatal("seeded generation is not deterministic")
			}
			if len(th.Trace) != 18 {
				t.Fatalf("trace count = %d", len(th.Trace))
			}
			if toLCH(th.Dark.Background).L >= toLCH(th.Dark.Foreground).L || toLCH(th.Light.Background).L <= toLCH(th.Light.Foreground).L {
				t.Fatal("background/foreground order")
			}
			for _, mode := range []Mode{Dark, Light} {
				s := th.Variant(mode)
				for _, i := range []int{1, 2, 3, 4, 5, 6, 9, 10, 11, 12, 13, 14} {
					normal := i % 8
					own := toLCH(*r.Slots[SlotNames[normal]].Reference).H
					hue := toLCH(s.ANSI[i]).H
					t.Logf("VIBE | %s | %s | %s | %s | %.2f | %.2f", name, mode, SlotNames[i], s.ANSI[i].Hex(), hue, own)
					for j := 1; j <= 6; j++ {
						if j == normal {
							continue
						}
						other := toLCH(*r.Slots[SlotNames[j]].Reference).H
						if hueDistance(hue, own) >= hueDistance(hue, other) {
							t.Errorf("%s %s hue %.2f closer to %s (%.2f) than own %.2f", mode, SlotNames[i], hue, SlotNames[j], other, own)
						}
					}
				}
			}
		})
	}
}
