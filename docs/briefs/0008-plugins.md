# 0008: plugins: GitHub sources, lock and cache (bd gowall-t5j.8)

## Goal
A template or a config to extend can be a GitHub file link. `gowall plugin add` pins the link to a
commit and caches the file; `apply`, `generate` and the TUI read only the cache, so they work
offline. `gowall.lock` makes the result the same on every machine.

## Files to read
- `docs/DESIGN.md` ("Plugins", "Five rules").
- `config/config.go` (Load, loadTables, `extends`, `Plugin`, Save), `config/dirs.go`.
- `engine/engine.go` (Plan, Generate), `internal/templates/` (Parse, Render, ExpandTarget).
- `internal/cli/` (command layout, init.go, testscript setup).
- `.golangci.yml`: `net/http` is allowed only in `internal/plugins`.

## Constraints
- Copy the repo patterns: plain functions, errors with context, injected `getenv`, table tests,
  testscript for the CLI. No new dependencies; `go-udiff` is approved for the update diff only
  (`github.com/aymanbagabas/go-udiff`, already in go.mod).
- Plugins are data: a template file or a TOML config. Never code.
- File links only: `https://github.com/<owner>/<repo>/blob/<ref>/<path>`. Folder links (packs)
  are out of scope: reject them with "folder links are not supported yet" and add the item to
  docs/known-issues.md.
- Names: `^[a-z0-9][a-z0-9-]*$`. Default name: the file stem (`waybar.css.tmpl` gives `waybar`).

### `internal/plugins`
- `type Source struct { Owner, Repo, Ref, Path string }`, `ParseLink(link string) (Source, error)`.
  Only `https`, host `github.com`, the `blob` form; no `..` in Path.
- `type Client struct { HTTP *http.Client; API, Raw string }`, `NewClient()` with
  `https://api.github.com` and `https://raw.githubusercontent.com` and a 30 s timeout.
  Tests use `httptest` servers for both.
  - `Resolve(ctx, Source) (commit string, error)`: `GET {API}/repos/{o}/{r}/commits/{ref}` with
    `Accept: application/vnd.github.sha`; the body is the 40-hex sha.
  - `Fetch(ctx, Source, commit) ([]byte, error)`: `GET {Raw}/{o}/{r}/{commit}/{path}`. At most
    1 MiB; non-200 is an error that names the URL.
- Lock: `gowall.lock` in the config folder, TOML, written atomically (copy the save pattern of
  `config/save.go`):
  ```toml
  [plugins.waybar]
  source = "https://github.com/someone/dots/blob/main/gowall/waybar.css.tmpl"
  commit = "<40 hex>"
  sha256 = "<64 hex>"
  ```
  `ReadLock(path) (Lock, error)` (missing file gives an empty lock), `WriteLock(path, Lock) error`.
- Cache: `<cache dir>/plugins/<commit>/<path>`. `Cached(cacheDir string, e Entry) ([]byte, error)`
  reads the file and checks its sha256 against the lock; a mismatch or a missing file is an error
  that says to run `gowall plugin fetch`.
- `ResolveLink(lock Lock, cacheDir string) func(link string) (string, error)`: maps a locked link
  to its cached path after the sha256 check; an unlocked link is an error that says to run
  `gowall plugin add <link>`.

### `config`
- Add `LoadWith(path string, resolve func(link string) (string, error)) (File, error)`; `Load`
  calls it with nil. In `loadTables`, an `https://` extends goes through `resolve`; with nil, keep
  today's error. Relative extends inside a cached plugin file are an error.

### `engine`
- `Generate` loads the config with `config.LoadWith` and the plugin resolver (lock next to the
  config, cache dir from a new `New` argument, `cacheDir`). Update callers.
- `Plan`: after the enabled templates, add each `[plugins.<name>]` with `enabled = true`, in name
  order. Its body comes from the cache (sha256 checked) and is parsed with `templates.Parse`. Its
  target is `[plugins.<name>] target` (required: "plugin <name> has no target; set it in the
  config"), expanded with `getenv`. Same duplicate-target check as templates. Template name in
  reports: `plugin:<name>`.
- No network in `engine`.

### `internal/cli`
- `gowall plugin add <link> [--name n] [--target path]`: parse, resolve the commit, fetch, write
  the cache, then the lock, then add `[plugins.<name>]` with `source`, `target` (if given) and
  `enabled = true` to the config through `config.Save` (it keeps a `.bak`). An existing name is an
  error. A config link (`.toml`) is cached and locked but not added as `[plugins.x]`: print a hint
  to set `extends = "<link>"`.
- `gowall plugin list`: name, short commit, target, enabled, `ok|missing|mismatch` for the cache.
- `gowall plugin update [name]`: resolve the ref again; if the commit changed, fetch and print a
  unified diff (go-udiff) of old and new content on stdout. Move the lock and cache only with
  `--yes`; without it, end with "run with --yes to update". No change: "up to date".
- `gowall plugin fetch`: download every locked entry at its locked commit into the cache and check
  sha256 (rebuilds the cache on a new machine).
- `gowall plugin remove <name>`: remove the lock entry and `[plugins.<name>]` from the config
  (Save keeps a `.bak`); leave the cache (it is keyed by commit).
- Only `plugin add|update|fetch` create a `Client`. Tests inject one: an unexported package var
  in `internal/cli` set by tests, the same way as other test hooks in the package (or a field on
  the command options if the package has that pattern).

### Demo tape
- `docs/demo/plugin.tape` per docs/demo/README.md. It needs network; the orchestrator records it.

## Tests (red first)
- ParseLink: good link, tree link, http, other host, `..`.
- Client against httptest: resolve, fetch, size limit, 404.
- Lock round trip; Cached ok, mismatch, missing.
- config.LoadWith: extends by locked link, unlocked link, nil resolver.
- engine.Plan with a cached plugin template, missing target, mismatch stops the plan.
- cli: add (with a test client), list, update without and with --yes, fetch, remove, and apply
  with a plugin works with no client (offline).

## Done when
`go test ./...` and `go vet ./...` pass. Do not commit. Final message: files, red and green output
per group, and the output of `plugin list` and `plugin update` from the tests.
