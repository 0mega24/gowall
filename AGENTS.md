# gowall

gowall turns one wallpaper into a full set of desktop colours through a config you build once: a
colour of a given character always lands in the same slot, so contrast and meaning hold from one
wallpaper to the next. Templates turn those colours into app themes.
Status: v3 rewrite on branch `rewrite`, started 2026-12-06. Only the skeleton exists (`gowall version`).

## Build and test
Dev environment: the Nix flake (`nix develop`, or direnv). The make verbs enter it when needed.

| Verb | Does |
|---|---|
| `make build` | `bin/gowall` with version ldflags |
| `make test` | unit tests (gotestsum); `RUN=regex` filters |
| `make lint` | golangci-lint (with depguard structure rules), statix, deadnix, actionlint, zizmor |
| `make fmt` / `make fmt-check` | gofumpt and gci (through golangci-lint), nixfmt |
| `make fix` | every automatic fix: lint fixes, format, Nix fixes, spelling, tidy modules |
| `make quick` | tidy-check, fmt-check, typos (in series: they compare the tree) |
| `make check` | merge gate: quick, then vet, lint, test, build in parallel |
| `make check-full` | check, race, govulncheck, the Nix package build and its tests |
| `make audit` | govulncheck |
| `make run ARGS="..."` | run gowall |
| `make snapshot` | local deb, rpm, pacman and tarballs in dist/ (goreleaser) |
| `make clean` | remove bin/, dist/, coverage, result |

- One package: `nix develop -c go test ./internal/<pkg>/`.
- After a go.mod change: `make tidy`, then a new `vendorHash` in nix/package.nix
  (`make nix-vendor-hash` writes it).
- Pinned Go tools are in go.tool.mod (`go tool -modfile=go.tool.mod <tool>`). Other tools come
  from the dev shell.

## Folder map
docs/ holds the public pages (site.json and its *.md, brand/) and docs/demo; the rest is local
only. A new page needs its line in .gitignore. The locked tree is in docs/DESIGN.md ("Locked project structure"). In short:
- `cmd/gowall/` – main only. `internal/cli/` – cobra commands. `internal/tui/` – Bubble Tea v2.
- `theme/`, `config/`, `engine/` – the public Go API (planned): pure generation, config, effects.
- `internal/{assign,templates,transaction,appearance,plugins,version}/` – one concern each.
- `examples/` – example templates and configs, installed to `share/gowall/examples`.
- `nix/` – package, dev shell, NixOS and home-manager modules.
- `docs/DESIGN.md` – the v3 design. `docs/decisions/` – decision records.

## Rules for this repo
- v3 is a fresh start: copy no code from v1 (main before `rewrite`) or the old v2 draft.
- No built-in templates or configs in the binary. Examples are plain files under `examples/`.
- `theme` is pure: no I/O (depguard). Only `internal/plugins` uses the network, and only for
  `plugin add|update`. Only `engine` writes user files, through `internal/transaction`.
- The tree is locked: change docs/DESIGN.md, then the allowlists in internal/layout_test.go.
- `//nolint` needs the linter name and a reason (nolintlint); an unused one fails the lint.
- Decision record (docs/decisions/NNNN-slug.md) for: a new dependency, a change to the config,
  lock or template header format, the stage order, or the locked tree.
- Update CHANGELOG.md `## [Unreleased]` with each user-visible change.
- The repo is public: CI runs on GitHub-hosted runners only.

## Orchestration (project part)
- Worktree: `tdm new <topic> gowall`. Merge check: `make check`. Go caches are shared.
- Builds need `nix develop`, so Codex sandboxes cannot run them. Builds go to Claude.

## Session start and end
Default.
