# 0010: TUI part 1: frame, read-only tabs, help popup (bd gowall-t5j.9)

## Goal
`gowall tui [image]` opens the workshop: the fixed 80×24 frame with the five tabs, live output
and stage strips, the Config, Palette and Preview tabs, the `?` help popup and the too-small
screen. Part 2 (brief 0011) adds editing (Config values, Adjust), Templates, save and the apply
dialog. Build part 1 so part 2 only adds to it.

## Files to read
- `docs/DESIGN.md` ("TUI", "Structure": tui calls engine, never golor, never writes files).
- `docs/tui-mockup.html`: the approved mockups. The JS functions `frame`, `helpBox`, `config`,
  `palette`, `preview`, `small` and the constants `C`, `TABS`, `STG`, `LIT`, `HELP`, `TABKEYS`,
  `FIELDS` are the visual spec: copy rows, widths, labels and colours. Open the page in no
  browser; read the code. Ignore its colour engine (gowall has the real one).
- `engine/engine.go`, `config/`, `theme/` (Theme, Sets, SlotTrace, Candidate, Diagnostic).
- `.golangci.yml`: `internal/tui` may not import `internal/cli` or golor.

## Constraints
- Charm v2 only: `charm.land/bubbletea/v2`, `charm.land/bubbles/v2` (if needed),
  `charm.land/lipgloss/v2`; all three are in go.mod. Read their APIs in the module cache; v2
  differs from v1 (`tea.KeyPressMsg`, `View() tea.View` or string per the version in go.mod).
- Package `internal/tui`. One `Model` (Bubble Tea) with the shared state: config `File`, decoded
  image, `theme.Theme`, current tab, selected rows, shown mode, help open, window size. One file
  per tab (`config.go`, `palette.go`, `preview.go`) with a `render…(m Model) []string` returning
  exactly 17 body rows of 80 cells; `frame.go` draws tabs (row 1), output strip (row 2), stage
  strip (row 3), rules, body, status line, key line. Overlays (help, too-small) are drawn over
  the frame like the mockup does.
- Engine additions (small, in `engine`): `(e *Engine) LoadConfig() (config.File, error)`,
  `DecodeImage(path string) (image.Image, error)` and
  `GenerateFrom(ctx, f config.File, img image.Image, path string) (Result, error)`, so the TUI
  decodes the image once and regenerates from the in-memory config. `Generate` uses them.
- Regenerate in a `tea.Cmd` (not in Update), with the result in a message; ignore stale results
  (a counter).
- Keys of part 1: `tab`/`shift+tab`, `1`…`5`, `↑ ↓ j k` (Config fields, Palette rows), `m`
  (dark/light), `?` and `esc` (help), `q` (quit), `o` is part 2. Help popup content per
  `TABKEYS` and the mockup's `helpBox`, centred, 60 wide; for keys of part 2 show them already.
- Colour swatches: two spaces with the colour as background (lipgloss). No Nerd Font glyphs.
  Respect `NO_COLOR`: then swatches show the hex text instead.
- Below 80×24: the too-small screen from the mockup's `small()`, with the real size.
- CLI: `gowall tui [image]` in `internal/cli`; no image: use the last image from
  `$XDG_STATE_HOME/gowall/last-image` if it exists, else exit 2 with usage. `gowall apply <image>`
  writes that file (one line, the absolute path) after a successful apply.
- No new dependencies beyond the three Charm modules.

## Tests (red first)
- Golden frames: drive the `Model` with messages (window size 80×24, a fixed test theme from a
  generated image, keys) and compare `View()` text with ANSI stripped against
  `internal/tui/testdata/*.golden` (update with `-update`). Frames: Config, Palette, Preview
  dark, Preview after `m`, help on Config, help on Palette, too small at 56×16.
- Every frame line is exactly 80 cells wide and there are exactly 24 lines (assert in a helper).
- Regenerate: a stale result message is ignored.
- cli: `gowall tui` with no image and no last-image exits 2; apply writes last-image.

## Demo tape
- `docs/demo/tui-help.tape`: open `~/Pictures/forest.png` in the TUI, `?`, wait, `esc`, `3`,
  `5`, `m`, `q`. The orchestrator records it.

## Done when
`go test ./...` and `go vet ./...` pass. Do not commit. Final message: files, red and green
output, and the Config and help golden frames as text.
