# 0009: appearance in the mode choice, and init enables templates (bd gowall-t5j.11)

## Goal
`[appearance] mode = "auto"` follows the desktop's colour scheme. `gowall init --templates a,b`
also enables those templates, so `gowall apply` works right after init.

## Files to read
- `engine/engine.go` (ResolveMode, Engine, New, Apply), `engine/engine_test.go`.
- `internal/appearance/appearance.go` (Scheme, Read).
- `internal/cli/init.go`, `internal/cli/engine.go`, `internal/cli/testdata/script/*.txtar`.
- `examples/configs/*.toml` (`ansi16.toml` has `enabled = []`; `xterm.toml` has no `[templates]`).
- `docs/demo/apply.tape`, `docs/demo/restore.tape` (a hidden `sed` enables templates today).

## Constraints
- Public API keeps gowall's own types only: no `appearance` type in an exported signature.
- `ResolveMode` becomes a method: `(e *Engine) ResolveMode(ctx, f config.File, override string)
  (theme.Mode, error)`. Order: override > `dark`/`light` in the config > `auto`: call the portal
  through an unexported field `readScheme func(context.Context) (appearance.Scheme, error)` (set
  to `appearance.Read` in `New`) with a 1 s deadline. `Dark` gives dark, `Light` gives light;
  `NoPreference` or any error gives dark. Update the callers.
- init: when `--templates` is given, the copied config gets `enabled = ["a", "b"]` (in flag
  order). If the copied config has a line `enabled = []` (with an optional trailing comment),
  replace that line and keep the comment. Otherwise append `\n[templates]\nenabled = [...]\n`.
  Then the result must load with `config.Load`; test both example configs.
- Remove the hidden `sed` lines from `docs/demo/apply.tape` and `docs/demo/restore.tape`.
- No new dependencies.

## Tests (red first)
- engine: ResolveMode with a fake readScheme: override wins; config dark/light win; auto with
  Dark, Light, NoPreference and an error.
- cli testscript: `gowall init --templates alacritty,kitty` then the config has both enabled and
  `gowall apply -n $WALLPAPER` lists both targets; same with `--config xterm`.

## Done when
`go test ./...` and `go vet ./...` pass. Do not commit. Final message: files, red and green output.
