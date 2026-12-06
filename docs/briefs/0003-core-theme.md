# 0003: core generation, the `theme` package (bd gowall-t5j.3)

## Goal
The pure engine of gowall v3: image + recipe → theme, through the nine fixed stages of
docs/DESIGN.md ("The pipeline"), with a trace per slot and diagnostics. Plus the test that proves
the core claim: one recipe, three very different images, every slot keeps its character.

## Files to read
- `docs/DESIGN.md`: "Five rules", "Structure", "The pipeline", "Config" (field names).
- `AGENTS.md`, `.golangci.yml` (depguard: `theme` may not import os, os/exec, net).
- golor v2.1.0 in the module cache: `palette` (`ExtractWeighted`, options), `convert`
  (`ToOKLab`, `ToOKLCH`, `FromOKLCHMapped`, `DeltaEOK`), `contrast` (`Ratio`).
  `go doc github.com/0mega24/golor/v2/palette` etc.

## Constraints
Packages: `theme/` (public) and `internal/assign/`. Add both to nothing else; the layout test
already allows them. No new dependency (golor v2.1.0 is already in go.mod).

`theme` API (keep names; add unexported helpers freely):
```go
type Color struct{ R, G, B uint8 }           // Hex() "#rrggbb"; ParseColor("#rrggbb"); MarshalText/UnmarshalText as hex
type Tuning struct{ Lightness, Chroma, Hue float64 } // L added (0..1), Chroma relative (-0.2 = 20% less), Hue degrees
type Process struct{ Algorithm string; Candidates int; Seed int64; MaxIterations, SampleSize int; MergeDistance float64 }
type Pairing struct{ Strength, TonePull float64 }
type Context struct{ ForegroundContrast, ANSIContrast, MinDistinct float64 }
type SlotSpec struct{ Reference *Color; Strength *float64; Adjust Tuning; LockLightness, LockChroma, LockHue *float64; Pin *Color }
type ExtraSpec struct{ From string; Reference *Color; Strength *float64; Adjust Tuning; Pin *Color }
type Recipe struct{ Process Process; Pairing Pairing; Blanket, Brights Tuning; Context Context; Slots map[string]SlotSpec; Colors map[string]ExtraSpec }
func Defaults() Recipe   // numbers only: kmeans, 24 candidates, seed 1, 32 iterations, sample 512, merge 0.04,
                         // strength 0.5, tone_pull 0.5, brights L +0.10, fg 4.5, ansi 3.0, distinct 0.05. No references.
func (Recipe) Validate() error // every normal slot (black..white) and background, foreground need a Reference; ranges; extras `from` a known slot or own reference
var SlotNames = []string{"black","red",...,"white","bright_black",...,"bright_white","background","foreground"}
type Stage string // "extract","filter","match","pull","blanket","per-slot","relate","context","pin"
type Mode string  // "dark","light"
type Candidate struct{ Color Color; Share float64 }
type StageColor struct{ Stage Stage; Mode Mode; Color Color } // Mode empty before context
type SlotTrace struct{ Name string; Extra bool; Reference *Color; Candidate int; Distance float64; Stages []StageColor }
type Sets struct{ ANSI [16]Color; Background, Foreground Color; Tones [8]Color; Colors map[string]Color }
type Diagnostic struct{ Severity string; Code string; Stage Stage; Slot string; Mode Mode; Message string } // severity "info"|"warn"
type Theme struct{ Candidates, Kept []Candidate; Trace []SlotTrace; Dark, Light Sets; Diagnostics []Diagnostic }
func (Theme) Variant(Mode) Sets
func Generate(ctx context.Context, img image.Image, r Recipe) (Theme, error)
```
Stage rules (DESIGN.md is the source; these settle the details):
1. extract: downscale so the longest side ≤ SampleSize (0 = off) by plain pixel sampling (no
   x/image), then `palette.ExtractWeighted` with algorithm, seed, iterations. Empty → error.
2. filter: walk candidates most frequent first; one closer than MergeDistance (`DeltaEOK`) to a kept
   one merges into it (shares add).
3. match: `internal/assign` gives each reference (normal slots, bg, fg, extras with a reference) a
   distinct kept candidate at least total OKLab distance. With fewer candidates than references,
   the unmatched ones take their nearest candidate (code `reused-candidate`). Codes `far-match`
   (distance > 0.12), `displaced` (its nearest candidate went to another slot).
4. pull, in OKLCH: hue moves toward the reference by strength (shortest arc); L and C by
   strength × tone_pull. An achromatic candidate (C < 0.02) takes the reference hue.
5. blanket: L + Lightness, C × (1 + Chroma), H + Hue. 6. per-slot: Adjust the same way, then locks
   set absolute channels. 7. relate: bright_x = normal_x (after 6) with Brights tuning, then the
   slot's own adjust and locks; a bright slot with its own Reference is matched like a normal slot
   instead. Extras with `from` derive from that slot with their Adjust.
8. context, per mode: dark uses bg/fg; light swaps them. Foreground moves in lightness only until
   ForegroundContrast (`contrast.Ratio`) holds. Each ANSI slot moves in lightness only until
   ANSIContrast holds (0 = off); exempt: black in dark; white and bright_white in light. Contrast
   fits search away from the background first, then toward the opposite endpoint if the first
   endpoint cannot meet the target. If neither endpoint meets it, use the endpoint with the higher
   ratio. If a normal and its bright both move, both take the larger shift magnitude, each in its
   own fitting direction. Code `contrast-adjusted` (info) per moved slot, `contrast-unmet` (warn)
   if neither endpoint can meet the target.
   Hue slots closer than MinDistinct (OKLab) → `indistinct` (warn), never moved. Extras skip it.
9. pin: exact pins overwrite last; a pin under the contrast target → `pin-contrast` (warn).
Tones: 8 steps from background to foreground in OKLab, per mode. Convert back with
`FromOKLCHMapped` (gamut map, no clipping). Color→golor and back through 8-bit RGB.
`ctx` is checked between stages.

`internal/assign`: `func Assign(cost [][]float64) []int` — Hungarian (Kuhn–Munkres), rows ≤ cols,
returns the column of each row, minimal total cost; O(n²m). Rows > cols: assign a unique column to
the cheapest set, -1 for the rest (theme handles -1 as reuse). Table tests incl. a case where
greedy nearest gives a worse total.

Tests (plain `testing`, table-driven; testify `require` allowed):
- Synthetic images built in the test (no files): `forest` (greens, browns, a dull red, an ochre,
  a grey-blue sky, a near-black and a near-white), `lake` (blues, teals, sand, a coral, a mauve),
  `dusk` (purples, oranges, pinks, a dark navy, a pale cream). Each a few regions of flat colour
  with small noise, about 200×120.
- **Same vibe, same slot**: with a recipe using these references
  black #282a2e, red #c87b7b, green #9fb890, yellow #d8c38a, blue #81a2be, magenta #b294bb,
  cyan #8abeb7, white #c5c8c6, background #1d1f21, foreground #e0e0e0, strength 0.5, for each image
  and each hue slot (red..cyan, and their brights): the output hue is closer to its own reference
  hue than to any other hue slot's reference hue. bg is darker than fg in dark; reversed in light.
- Determinism: Generate twice → equal Theme. Seeded.
- Each stage rule above has at least one focused test (pull at 0 and 1, blanket units, lock,
  relate, contrast fit and exemptions, pin and pin-contrast, reuse with too few candidates).
- `Validate` errors name the field.

Non-goals: config files, TOML, templates, CLI, TUI, files on disk. No presets in code.

## Done when
`go test ./theme/... ./internal/assign/...` and `go vet ./...` pass. Final message: files, test
output, and the same-vibe test's table (image × slot → output hex, hue, reference hue).
Do not commit; the orchestrator commits.

## Sandbox notes
No network: modules are downloaded; use `GOPROXY=off GOFLAGS=-mod=mod`. If the Go build cache is
not writable, use `GOCACHE=$PWD/.gocache` and delete it at the end. `go` is on PATH outside Nix.
