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

- 2026-12-06: M4b engine apply/restore: image generation, local template plans, journaled atomic
  writes and conflict checks, CLI commands and exit codes, and four demo tapes. Offline
  `go test ./...` and `go vet ./...` pass with the installed Nix Go toolchain.

- 2026-12-06: Fixed engine/transaction review findings H1-H4 and M5/M6/M8 with failing
  regression tests first; offline Go 1.27.4 package checks, full tests, and vet pass.

- 2026-12-06: M4 appearance: portal colour-scheme reader, legacy Read fallback, parser and private
  bus tests. Parser and no-bus tests and go vet pass; sandbox socket restrictions block portal
  integration. Installed golangci-lint targets Go 1.26 and cannot lint this Go 1.27 module.
