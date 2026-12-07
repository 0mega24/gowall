# 0011: TUI part 2: editing, Adjust, Templates, save and the apply dialog (bd gowall-t5j.9)

## Goal
The workshop becomes useful: change Config values, tune slots on the Adjust tab with the
per-stage trace, see and diff templates, save the config, and apply from the TUI. Part 1 (brief
0010, `internal/tui`) is merged; add to it, keep its structure and golden-frame tests.

## Files to read
- `docs/briefs/0010-tui-frame.md`, `internal/tui/*`, `docs/tui-mockup.html` (functions `adjust`,
  `templates`, `box`, the `TABKEYS`, `HELP` and walkthrough frames).
- `engine/engine.go` (Plan, Apply, GenerateFrom, Templates), `config/` (File, Save),
  `internal/templates/`, `theme/` (SlotTrace stages, Diagnostic).
- `docs/demo/README.md` (tape table: `tui`, `tui-tune`, `tui-apply`), `docs/demo/tui-help.tape`.

## Constraints
- Copy part 1 patterns: one file per tab with `render…(m Model) []string` (17 rows × 80 cells),
  regenerate in a `tea.Cmd` with a generation counter, golden frames with ANSI stripped.
- The TUI never writes files itself and never uses the network. It saves through `config.Save`
  and applies through the engine. Add `(e *Engine) ApplyResult(ctx, res Result, mode theme.Mode,
  dryRun bool) (Report, error)` (the in-memory config); `Apply` calls it.
- Config tab: `← →` step the selected value (algorithm cycles kmeans/mediancut/octree;
  candidates ±1; seed ±1; sample_size ±64; merge_distance ±0.005; strength and tone_pull ±0.05;
  blanket and brights L ±0.01, C ±0.05, H ±5; contrast ±0.5); `enter` types a value (bubbles
  textinput), `enter` keeps it, `esc` drops it; invalid input shows the validation error in the
  status line and keeps the old value.
- Adjust tab (mockup `adjust`): slot list with ref, img and out swatches and the first flag; the
  right pane shows reference, matched candidate and ΔE, the colour after each stage (L C H), pin,
  adjust and up to two diagnostics. Keys: `l/L c/C h/H` adjust the slot's lightness ±0.01,
  chroma ±0.05, hue ±5°; `s/S` strength ±0.05; `p` pins the current output (toggle); `x` resets
  the slot's adjust, strength and pin; `r` sets the reference to the current output.
- Templates tab (mockup `templates`): templates from the config folder and enabled plugins with
  `[x]`/`[ ]` and their source (`example`, `mine`, `plugin`); `space` toggles enabled; `v` cycles
  rendered, source, diff against the file on disk (go-udiff, unified, colours: removed red, added
  green). Show target and include. No network key: for plugins show "gowall plugin update".
- Dirty state: any change sets ● in the header. `ctrl+s` saves (status "saved; old config kept
  as config.toml.bak"). `q` with unsaved changes asks once ("unsaved changes: q again to quit").
- Apply dialog (mockup `box`, 48 wide, centred over the body): `A` plans with the in-memory config
  and lists each target with new/changed/unchanged; `y` applies, `n`/`esc` cancels. After apply:
  status "applied N files · gowall restore undoes". Errors show in the status line.
- `o` opens another image: a text input for the path; decode, regenerate, header shows the name.
- Part 1 polish, seen in the recordings: Preview sample lines fill the whole pane width with the
  variant background; the status line counts only `warn` diagnostics ("N warnings"); the help
  popup has no grey shadow column or row (fill its background like the mockup); the light
  "black bg" sample uses the variant bg colour as text.
- No new dependencies (bubbles and go-udiff are in go.mod).

## Tests (red first)
- Golden frames: Adjust on red after `S S L L`, Templates rendered and diff, the apply dialog,
  the dirty header, the quit warning, the Config text input.
- Behaviour: each key changes the in-memory config as stated; `ctrl+s` writes through Save into
  a temp config; `y` in the dialog applies into a temp tree (engine with temp dirs); `esc` in the
  input drops the value; stale regenerate results are ignored.

## Demo tapes
- `docs/demo/tui.tape` (the full walkthrough of docs/demo/README.md), `tui-tune.tape`,
  `tui-apply.tape`. Each sets `Set Height 820` after the theme Source line (the TUI needs 24 rows).

## Done when
`make check` passes on dev-02 (you may run it). Commit on the branch in logical steps
(Conventional Commits, no trailers) and push. Report: files, red and green per test group, the
`make check` tail, and the Adjust and apply-dialog golden frames.
