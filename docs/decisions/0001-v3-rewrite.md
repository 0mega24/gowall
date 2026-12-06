# 0001: v3 is a ground-up rewrite, and its stack

Status: accepted (2026-12-06)

## Context

v1 (main) has a monolithic TUI, HSV colour maths on golor v0.1.0, templates copied once into the
user's home, whole-file config targets and no undo. A v2 draft was written in October 2026 but
never committed; the maintainer set it aside. The maintainer asked for a full fresh start that
keeps gowall's purpose: one image, a reusable pairing config, stable slots, themes from templates.

## Decision

- v3 starts from an empty tree on branch `rewrite`, module `github.com/0mega24/gowall/v3`.
  No code is copied from v1 or the v2 draft. History is kept: the branch starts from main.
- Dev environment, packaging and layout follow tandem (and wallforge for installed data files).
- Stack, chosen by the maintainer:
  - CLI: `github.com/spf13/cobra`.
  - Config: `github.com/pelletier/go-toml/v2` (strict decoding with `DisallowUnknownFields`).
  - TUI: the Charm v2 set, `charm.land/bubbletea/v2`, `charm.land/bubbles/v2`,
    `charm.land/lipgloss/v2`.
  - Colour: `github.com/0mega24/golor/v2`.
  - Each is added to go.mod with the first code that uses it.
- No built-in templates or configs: examples are files under `examples/`.
- CI runs on GitHub-hosted runners, because the repo is public.
- Linux only (amd64, arm64): the appearance portal and the themed apps are Linux desktop programs.

## Consequences

- depguard bans BurntSushi/toml and the Charm v1 modules, so a stray import fails the lint.
- v1 stays on main until v3 replaces it; the merge is a decision for the maintainer.
- A later change of CLI, config or TUI library needs a new decision record.
