// Package theme generates inspectable desktop colors without I/O.
package theme

import (
	"fmt"
	"maps"
	"strconv"
)

type Color struct{ R, G, B uint8 }

func (c Color) Hex() string { return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B) }
func ParseColor(s string) (Color, error) {
	if len(s) != 7 || s[0] != '#' {
		return Color{}, fmt.Errorf("color: expected #rrggbb, got %q", s)
	}
	n, err := strconv.ParseUint(s[1:], 16, 24)
	if err != nil {
		return Color{}, fmt.Errorf("color %q: %w", s, err)
	}
	return Color{uint8((n >> 16) & 255), uint8((n >> 8) & 255), uint8(n & 255)}, nil
}
func (c Color) MarshalText() ([]byte, error) { return []byte(c.Hex()), nil }
func (c *Color) UnmarshalText(text []byte) error {
	v, err := ParseColor(string(text))
	if err != nil {
		return err
	}
	*c = v
	return nil
}

type (
	Tuning  struct{ Lightness, Chroma, Hue float64 }
	Process struct {
		Algorithm                 string
		Candidates                int
		Seed                      int64
		MaxIterations, SampleSize int
		MergeDistance             float64
	}
)

type (
	Pairing  struct{ Strength, TonePull float64 }
	Context  struct{ ForegroundContrast, ANSIContrast, MinDistinct float64 }
	SlotSpec struct {
		Reference                          *Color
		Strength                           *float64
		Adjust                             Tuning
		LockLightness, LockChroma, LockHue *float64
		Pin                                *Color
	}
)

type ExtraSpec struct {
	From      string
	Reference *Color
	Strength  *float64
	Adjust    Tuning
	Pin       *Color
}
type Recipe struct {
	Process          Process
	Pairing          Pairing
	Blanket, Brights Tuning
	Context          Context
	Slots            map[string]SlotSpec
	Colors           map[string]ExtraSpec
}

var SlotNames = []string{"black", "red", "green", "yellow", "blue", "magenta", "cyan", "white", "bright_black", "bright_red", "bright_green", "bright_yellow", "bright_blue", "bright_magenta", "bright_cyan", "bright_white", "background", "foreground"}

type (
	Stage string
	Mode  string
)

const (
	Extract      Stage = "extract"
	Filter       Stage = "filter"
	Match        Stage = "match"
	Pull         Stage = "pull"
	Blanket      Stage = "blanket"
	PerSlot      Stage = "per-slot"
	Relate       Stage = "relate"
	ContextStage Stage = "context"
	Pin          Stage = "pin"
)

const (
	Dark  Mode = "dark"
	Light Mode = "light"
)

type Candidate struct {
	Color Color
	Share float64
}
type StageColor struct {
	Stage Stage
	Mode  Mode
	Color Color
}
type SlotTrace struct {
	Name      string
	Extra     bool
	Reference *Color
	Candidate int
	Distance  float64
	Stages    []StageColor
}
type Sets struct {
	ANSI                   [16]Color
	Background, Foreground Color
	Tones                  [8]Color
	Colors                 map[string]Color
}
type Diagnostic struct {
	Severity string
	Code     string
	Stage    Stage
	Slot     string
	Mode     Mode
	Message  string
}
type Theme struct {
	Candidates, Kept []Candidate
	Trace            []SlotTrace
	Dark, Light      Sets
	Diagnostics      []Diagnostic
}

func (t Theme) Variant(mode Mode) Sets {
	s := t.Dark
	if mode == Light {
		s = t.Light
	}
	colors := make(map[string]Color, len(s.Colors))
	maps.Copy(colors, s.Colors)
	s.Colors = colors
	return s
}
