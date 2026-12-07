# Progress

Plan: docs/DESIGN.md, "First milestones".

- 2026-12-06: v3 skeleton on branch `rewrite` (tdm space `rewrite`): v1 tree removed, cobra root with
  `version`, Nix flake and modules, Makefile verbs, golangci + depguard, layout test, goreleaser,
  GitHub-hosted CI, design and decision 0001. Plan page: https://claude.ai/artifact/STQgqvaFm2pBD6s3WX9sm4
  TUI mockups: https://claude.ai/artifact/Ddfs7nshwPmvqU1qpqMJsN

- 2026-12-06: demo pipeline (bd gowall-t5j.1, branch `demo`): `make demo` records docs/demo/*.tape with vhs
  and JetBrains Mono from nixpkgs; version.gif in the README; three sample wallpapers; tape plan in
  docs/demo/README.md.

- 2026-12-06: M2 core (branch `core`): `theme.Generate` with the nine stages, `internal/assign`
  (Hungarian), and TestSameVibe on three landscapes. The fixed 50% hue pull let magenta take a
  brown candidate, so the pull stage now has a hue guard (`hue-guard` warning). Review fixes: paired
  contrast shifts keep each slot's direction, contrast fits fall back to the other endpoint, and
  the guard inset scales in narrow sectors.

- 2026-12-06: M3 config (branch `config`): package `config` (strict TOML over theme defaults,
  local extends, atomic save with .bak), example configs ansi16 and xterm, `gowall init` and
  `gowall config check`, testscript CLI tests.

- 2026-12-06: M4a templates (branch `templates`): `internal/templates` (TOML header, loading,
  named-key rendering) and eight example templates: alacritty, foot, ghostty, gtk, kitty, rofi,
  shell, waybar.

- 2026-12-06: M4b engine (branch `engine`): `engine` (generate, plan, apply, restore),
  `internal/transaction` (backups, atomic writes, journal, conflict-aware restore, symlink-safe),
  CLI generate, template list/render, apply, restore with exit codes 0-4, four demo tapes. A Codex
  review found four high and three medium issues; all fixed with tests.

- 2026-12-06: M5 appearance (branch `appearance`): `internal/appearance` reads the portal
  color-scheme (ReadOne, then Read). Tests run a private dbus-daemon; the engine wiring is next.

- 2026-12-06: wired auto appearance through the engine with a one-second portal deadline and dark
  fallback; init enables selected templates in both example configs. Removed demo setup edits.
  Vet and affected tests pass; the full test run is blocked only by sandbox-denied private D-Bus
  sockets in the two existing appearance integration tests. Lint is left to the orchestrator.

- 2026-12-06: locked the example neutral lightness values to their references and made hue guards
  info diagnostics. Generate and apply show info only with -v/--verbose. Red tests exposed weak
  neutral roles, warning labels for info, and the missing flag; affected packages and go vet ./...
  pass. go test ./... passes except the two existing appearance tests: the sandbox denies private
  D-Bus socket binds. Lint is left to the orchestrator. No commit; existing changes and GIFs kept.

- 2026-12-06: M6 plugins (brief 0008): GitHub file sources, commit and SHA-256 lock, verified
  cache, linked config inheritance, offline plugin plans, CLI add/list/update/fetch/remove, and
  a plugin demo tape. Go vet passed; the full test run passed except socket tests blocked by the
  sandbox (private D-Bus and httptest servers). No commit.

- 2026-12-06: M6a TUI frame (brief 0010, branch `tui`): fixed workshop frame, read-only Config,
  Palette and Preview, per-tab help, small-terminal screen, and saved-image startup. Generation
  commands reuse the decoded image and ignore stale results. Added seven golden frames and a
  help demo tape. Vet passed; all changed packages passed tests. The full test run hit the sandbox Unix-socket
  restriction in the existing appearance tests. Changes remain uncommitted for the orchestrator.
- 2026-12-06: M7 TUI part 2 (brief 0011, branch `tui2`): Config editing (steps and typed values),
  Adjust tab with the per-stage trace and slot keys, Templates tab (toggle, rendered, source,
  diff), save, apply dialog through `engine.ApplyResult`, open image, dirty marker and quit
  warning. Fixed lost backgrounds after inner ANSI resets. Seven new golden frames; tui, tui-tune
  and tui-apply tapes (gifs not recorded).
