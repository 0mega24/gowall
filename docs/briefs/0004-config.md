# 0004: config file, example configs, `gowall init` and `gowall config` (bd gowall-t5j.4)

## Goal
The public `config` package reads, checks, merges and saves `$XDG_CONFIG_HOME/gowall/config.toml`
and turns it into a `theme.Recipe`. Example configs ship under `examples/configs/`. The CLI gets
`gowall init`, `gowall config path` and `gowall config check`.

## Files to read
- `docs/DESIGN.md` ("Config", "Templates, examples and integrations", "Plugins" for `extends`).
- `theme/` (Recipe, Defaults, Validate, SlotNames, Color text marshalling), `internal/cli/cli.go`.
- go-toml v2 docs in the module cache (`Decoder.DisallowUnknownFields`, `StrictMissingError`).

## Constraints
- Package `config` (public). Deps: `github.com/pelletier/go-toml/v2` (in go.mod already) and, for
  tests, `github.com/rogpeppe/go-internal/testscript` (in go.mod already).
- `type File struct` mirrors the TOML: `Extends string`; `Process`, `Pairing`, `Blanket`, `Brights`,
  `Context` (theme types or local copies with toml tags, snake_case keys as in DESIGN.md);
  `Slots map[string]SlotSpec`, `Colors map[string]ExtraSpec`;
  `Templates struct{ Enabled []string; Targets map[string]string }`;
  `Plugins map[string]Plugin` with `Source, Target string; Enabled bool`;
  `Appearance struct{ Mode string }` ("auto"|"dark"|"light", default "auto").
- `Load(path string) (File, error)`: strict decode; unknown key → error with file and line.
  Absent keys keep `theme.Defaults()` values: decode into a value pre-filled with defaults.
- `extends`: a path relative to the file's folder, loaded first; the child overlays it key by key,
  also inside `[slots.x]` and `[colors.x]` tables (a child `[slots.red] strength` keeps the base's
  `reference`). Chains are allowed; a cycle is an error naming the files. An `http(s)://` value is
  an error "extends by link needs plugins (not yet supported)"; plugins come in a later task.
- `(File) Recipe() (theme.Recipe, error)` then `theme.Recipe.Validate`.
- `Save(path string, f File) error`: write a temp file in the same folder, fsync, keep the old
  file as `config.toml.bak`, rename. `Encode` writes keys in DESIGN.md order.
- `Capture(f File, th theme.Theme, m theme.Mode) File`: the output colours of mode m become the
  slot references (normal slots, bg, fg).
- `Dirs(getenv func(string) string)` returns config, cache and state folders from XDG variables
  with the usual fallbacks under HOME. No `os.Getenv` inside `config` beyond this injected func.
- Example configs: `examples/configs/ansi16.toml` (muted references from DESIGN.md: black #282a2e,
  red #c87b7b, green #9fb890, yellow #d8c38a, blue #81a2be, magenta #b294bb, cyan #8abeb7,
  white #c5c8c6, background #1d1f21, foreground #e0e0e0) with every key at its default and a short
  comment on each; `examples/configs/xterm.toml` with classic references (black #000000,
  red #cd0000, green #00cd00, yellow #cdcd00, blue #0000ee, magenta #cd00cd, cyan #00cdcd,
  white #e5e5e5, background #000000, foreground #ffffff) and only what differs.
- CLI (cobra, in `internal/cli`, one file per command group):
  - `gowall init [--config ansi16] [--templates a,b,...] [--list]`: finds the examples folder in
    this order: `$XDG_DATA_HOME/gowall/examples`, each `$XDG_DATA_DIRS` entry (default
    `/usr/local/share:/usr/share`) + `/gowall/examples`, then `<executable dir>/../share/gowall/examples`.
    Copies `configs/<name>.toml` to `config.toml` and each `templates/<t>.tmpl` to `templates/`.
    Never overwrites an existing file (error names it). `--list` prints the examples and, for each
    one already copied, `same` or `changed`.
  - `gowall config path` prints the config file path. `gowall config check` loads, validates and
    prints the effective config as TOML on stdout; errors on stderr, exit 1.
  - No config file: commands that need one say "no config at <path>; run gowall init" (exit 1).
- testscript tests for the CLI in `internal/cli/testdata/script/*.txtar` with a private HOME and
  XDG variables. Unit tests for `config` (table-driven).
- Add a CHANGELOG line under `## [Unreleased]`.
- Docs: a short "Getting started" section in README.md (init, config check). Keep it short.

Non-goals: plugin fetching, templates rendering, apply, capture from the CLI (needs the engine).

## Done when
`go test ./...` and `go vet ./...` pass. Tests cover: defaults for absent keys, unknown key with
line, extends overlay inside a slot table, cycle, link error, Save keeps .bak, Capture, init copy +
refuse overwrite + --list same/changed, config check output and the no-config message.
Final message: files, test output. Do not commit; the orchestrator commits.

## Sandbox notes
No network: modules are downloaded; use `GOPROXY=off GOFLAGS=-mod=mod`. If the Go build cache is
not writable, use `GOCACHE=$PWD/.gocache` and delete it at the end.
