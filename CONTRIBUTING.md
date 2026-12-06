# Contributing to gowall

Thanks for your interest in contributing. This document covers how to get set up, the conventions we follow, and how to get a change merged.

## Getting started

```sh
git clone https://github.com/0mega24/gowall
cd gowall
nix develop        # or direnv; the make targets enter the dev shell themselves
```

### Prerequisites

[Nix](https://nixos.org/download) with flakes. The dev shell has the pinned Go, golangci-lint,
gofumpt, goreleaser and the Nix and workflow linters. Without Nix you need Go 1.27 or newer to
build, but the checks expect the dev shell.

## Development workflow

```sh
make test      # unit tests (RUN=regex to filter)
make lint      # golangci-lint, statix, deadnix, actionlint, zizmor
make fmt       # gofumpt, gci and nixfmt
make fix       # every automatic fix
make check     # the merge gate: format, spelling, vet, lint, tests, build
make help      # every target
```

`make check` must pass before opening a PR. CI runs the same target, plus the race detector,
govulncheck and `nix flake check`.

## Making changes

1. Fork the repo and create a branch from `main`.
2. Branch names should follow the prefix convention: `feat/`, `fix/`, `chore/`, `docs/`.
3. Keep changes focused, one logical change per PR.
4. Add or update tests for any behavior change.
5. Read `docs/DESIGN.md` first. A change to the config, lock or template header format, the stage
   order, a new dependency or the project layout needs a decision record in `docs/decisions/`.
6. Add user-visible changes to `CHANGELOG.md` under `## [Unreleased]`.

## Commit messages

We follow the conventional commits style:

```
<type>(<scope>): <short description>

<optional body>
```

Types: `feat`, `fix`, `chore`, `ci`, `docs`, `test`, `refactor`. A scope is welcome: `feat(theme): ...`.

- Use the imperative mood in the subject line ("add", not "adds" or "added")
- Keep the subject line under 72 characters
- Reference issues in the body where relevant

## Submitting a pull request

- Open a PR against `main`
- Fill in the PR template
- A PR should pass all CI checks before review
- We land PRs with a **merge commit**. Clean up your branch first so each commit is one logical step that builds.

## Reporting issues

Please open a GitHub issue with enough detail to reproduce the problem: `gowall version`, how you installed it, OS and desktop, the command, and the actual vs expected output.
