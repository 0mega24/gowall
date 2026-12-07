# 0006: engine, apply and restore, and the CLI commands (bd gowall-t5j.6)

## Goal
`gowall generate`, `gowall template list|render`, `gowall apply` and `gowall restore` work end to
end. `apply` is the only command that writes user files. Every write is backed up and journaled,
and `restore` undoes the last apply unless a file was edited since.

## Files to read
- `docs/DESIGN.md` ("Five rules", "Structure", "Apply and restore", "Templates").
- `config/` (Load, File, Recipe, Dirs, save.go for the atomic write pattern).
- `internal/templates/` (Load, Template, ExpandTarget, Data, Render).
- `theme/` (Generate, Theme, Mode, Diagnostic).
- `internal/cli/` (Run, the existing commands, testscript setup in script_test.go).
- `docs/demo/README.md` and `docs/demo/version.tape` (tape format).

## Constraints
- Copy the repo patterns: plain functions, errors returned with context, table tests, testscript
  for the CLI with a private HOME and XDG variables, injected `getenv` (no `os.Getenv` in
  `engine` or `internal/transaction`).
- No new dependencies. Images: `image/png`, `image/jpeg` and `image/gif` from the standard library.

### `internal/transaction`
- `type Write struct { Target string; Data []byte; Template string }`.
- `Apply(stateDir string, writes []Write) (Journal, error)`:
  - Refuse with an error when a journal with status `running` exists (an interrupted apply):
    "previous apply was interrupted; run gowall restore".
  - Make `stateDir/journal/<id>/` (id: UTC time `20061207T150405.000000000Z`, sortable). Write
    `journal.json` first with status `running`, then update it after each file.
  - Per write, in order: skip if the target already has the same bytes (entry status
    `unchanged`). Else copy the old file (if any) into the journal folder, then write the target
    through a temp file in the same folder, fsync, rename. Keep the old file mode; new files 0644,
    new parent folders request 0755, subject to the process umask. Entry: target, template, existed, backup file name, sha256 of the
    new content.
  - All done: status `done`. A failure after one or more targets changed: status `partial`, return
    an error that wraps `ErrPartial`. A failure before any change: status `failed`, plain error.
- `Restore(stateDir string) (Journal, error)`:
  - Take the newest journal whose status is not `restored` or `failed`. None: error "nothing to
    restore".
  - Check every entry first: the target content must have the journaled sha256 (or, for a
    `running`/`partial` journal, may still have the old content: then skip it). Any other content
    is a conflict: change nothing, return an error that wraps `ErrConflict` and names the files.
  - Then put back each backup (atomic write), or remove targets that did not exist before. Status
    `restored`.
- Not in scope: pruning old journals (write it in docs/known-issues.md).

### `engine` (public)
- `New(configPath, stateDir string, getenv func(string) string) *Engine`.
- `Generate(ctx, imagePath string) (Result, error)`: load config, `Recipe()`, decode the image,
  `theme.Generate`. `Result` holds the config `File`, the `theme.Theme` and the image path.
- `ResolveMode(f config.File, override string) (theme.Mode, error)`: override (`dark`/`light`) >
  `[appearance] mode` (`dark`/`light`) > `auto` gives dark. Write a comment that M5 adds the
  desktop portal for `auto`.
- `Plan(res Result, mode theme.Mode) ([]transaction.Write, error)`: templates from
  `<config dir>/templates` only (plugins come in M6). Only names in `[templates] enabled`, in that
  order; an enabled name with no template file is an error. `[templates] targets.<name>` overrides
  the header target; expand with `getenv`. Two templates with one target is an error. Render with
  `templates.Data(th, mode, filepath.Base(imagePath))`.
- `Apply(ctx, imagePath, override string, dryRun bool) (Report, error)`: generate, plan, then
  `transaction.Apply` unless dryRun. `Report` lists each target, template and status (`new`,
  `changed`, `unchanged`), the mode, and the theme diagnostics.
- `Restore(ctx) (Report, error)`.

### `internal/cli`
- `gowall generate <image> [--mode dark|light] [--json]`: text table on stdout (slot, dark hex,
  light hex for the 16 ANSI slots, bg, fg, then extras); `--json` prints the `theme.Theme` as JSON.
  Diagnostics go to stderr as `warn <code> <slot>: <message>`.
- `gowall template list`: name, target, enabled yes/no. `gowall template render <name> <image>
  [--mode]`: the rendered text on stdout; works for templates that are not enabled.
- `gowall apply <image> [-n|--dry-run] [--mode]`: one line per target (`new|changed|unchanged
  <target>`), then the include hint of each new target's template on stderr.
- `gowall restore`: one line per restored or removed target.
- Exit codes (DESIGN.md): 0 ok; 1 error, nothing written; 2 usage (unknown command, bad flag,
  wrong argument count; change TestUnknownCommand to expect 2); 3 restore conflict
  (`ErrConflict`); 4 partial apply (`ErrPartial`). Map them in `Run` with `errors.Is`/`errors.As`.
- No config file: say so and point to `gowall init`, exit 1.

### Demo tapes
- Add `docs/demo/init.tape`, `generate.tape`, `apply.tape`, `restore.tape`, copied from
  `version.tape`. init: `gowall init --templates alacritty,kitty`, `gowall init --list`.
  generate: `gowall generate ~/Pictures/forest.png`. apply: `gowall apply -n ~/Pictures/lake.png`,
  then `gowall apply ~/Pictures/lake.png`. restore: `gowall restore`. Each non-init tape runs
  `gowall init --templates alacritty,kitty` hidden after `setup.sh`. The orchestrator records them;
  you do not need vhs.

## Tests (red first)
- transaction: apply new + changed + unchanged files, then restore gives the old tree byte for
  byte (and file modes); restore after a user edit returns ErrConflict and changes nothing; a write
  that fails midway (target folder made read-only) gives ErrPartial and restore undoes the written
  part; an interrupted journal (`running`) blocks the next apply and restore handles it.
- engine: plan order, target override, duplicate target, missing enabled template, mode choice.
- cli testscript: generate (text and --json), template list/render, apply -n writes nothing, apply
  then restore, restore conflict exits 3, usage error exits 2, no config exits 1.

## Done when
`go test ./...` and `go vet ./...` pass. Do not commit; the orchestrator commits. Final message:
files changed, red and green output per test group, and the text output of `gowall apply` and
`gowall restore` from the testscript.
