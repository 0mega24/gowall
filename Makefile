# gowall — Makefile
# Run `make` or `make help` to see the targets.

# ---- Shell and make behaviour ------------------------------------------------
SHELL         := bash
.SHELLFLAGS   := -euo pipefail -c
.ONESHELL:
.DELETE_ON_ERROR:
.DEFAULT_GOAL := help
MAKEFLAGS     += --warn-undefined-variables --no-builtin-rules --no-print-directory
.SUFFIXES:

# Every build and test runs at low CPU and IO priority, so the desktop stays usable while
# worktrees build. LOWPRIO=0 turns it off (benchmarks, and demo: vhs drops frames at low priority).
LOWPRIO ?= $(if $(filter demo,$(MAKECMDGOALS)),0,1)
ifeq ($(LOWPRIO),1)
$(shell renice -n 19 -p $$PPID >/dev/null 2>&1; ionice -c 3 -p $$PPID >/dev/null 2>&1)
endif
# Use the dev shell when not in it already.
IN_NIX_SHELL ?=
ifeq ($(IN_NIX_SHELL),)
DEV ?= nix develop -c
else
DEV ?=
endif

# ---- Project ----------------------------------------------------------------
BINARY   := gowall
MODULE   := $(shell awk '/^module /{print $$2; exit}' go.mod)
PKG      := ./cmd/$(BINARY)
BIN_DIR  := bin
DIST_DIR := dist
PREFIX   ?= $(HOME)/.local
DESTDIR  ?=

# ---- Version (from git; overridable: make VERSION=1.2.3 build) ---------------
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT  ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
DATE    ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)

LDFLAGS := -s -w \
	-X $(MODULE)/internal/version.Version=$(VERSION) \
	-X $(MODULE)/internal/version.Commit=$(COMMIT) \
	-X $(MODULE)/internal/version.Date=$(DATE)

# ---- Tools --------------------------------------------------------------------
GO          ?= go
BUILD_FLAGS ?= -trimpath
export CGO_ENABLED ?= 0
# GOWORK=off: -modfile does not work in workspace mode, for example in a tandem space with a go.work.
GOTOOL      := $(DEV) env GOWORK=off $(GO) tool -modfile=go.tool.mod
GOTESTSUM   := $(GOTOOL) gotestsum
GOLANGCI    ?= golangci-lint
NIXFMT      ?= nixfmt
TEST_FLAGS  ?=
RUN         ?=
ARGS        ?=

# Fail early with a clear message if a required tool is missing. Skipped when DEV enters the shell.
need = $(if $(DEV),,@command -v $(1) >/dev/null 2>&1 || { echo "error: '$(1)' not found. Run 'nix develop'."; exit 1; })

# Run a command and fail if it changed the working tree. Works on a dirty tree too: it compares
# the tree before and after, not against HEAD.
define unchanged
	before="$$(git status --porcelain -uall; git diff)"
	$(1)
	after="$$(git status --porcelain -uall; git diff)"
	if [[ "$$before" != "$$after" ]]; then
	  echo "error: $(2)"
	  git status --short
	  exit 1
	fi
endef

# ---- Help ---------------------------------------------------------------------
.PHONY: help
help: ## Show this help
	@awk 'BEGIN {FS = ":.*?## "; printf "Usage: make <target> [VAR=value]\n\n"} \
	  /^##@/ {printf "\n\033[1m%s\033[0m\n", substr($$0, 5)} \
	  /^[a-zA-Z0-9_.-]+:.*?## / {printf "  \033[36m%-18s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

##@ Build
.PHONY: build
build: ## Build bin/gowall
	$(DEV) $(GO) build $(BUILD_FLAGS) -ldflags '$(LDFLAGS)' -o $(BIN_DIR)/$(BINARY) $(PKG)

.PHONY: install
install: build ## Install to $(PREFIX) (default ~/.local): binary and examples
	install -Dm755 $(BIN_DIR)/$(BINARY) $(DESTDIR)$(PREFIX)/bin/$(BINARY)
	install -d $(DESTDIR)$(PREFIX)/share/gowall/examples
	cp -R examples/. $(DESTDIR)$(PREFIX)/share/gowall/examples/

.PHONY: uninstall
uninstall: ## Remove the installed binary and examples
	rm -f $(DESTDIR)$(PREFIX)/bin/$(BINARY)
	rm -rf $(DESTDIR)$(PREFIX)/share/gowall

.PHONY: run
run: ## Run gowall with ARGS, e.g. make run ARGS="version"
	$(DEV) $(GO) run $(BUILD_FLAGS) -ldflags '$(LDFLAGS)' $(PKG) $(ARGS)

##@ Quality
.PHONY: fmt
fmt: ## Format Go (gofumpt, gci) and Nix files
	$(DEV) $(GOLANGCI) fmt
	git ls-files -z '*.nix' | xargs -0r $(DEV) $(NIXFMT)

.PHONY: fmt-check
fmt-check: ## Fail if any file needs formatting
	$(DEV) $(GOLANGCI) fmt --diff
	git ls-files -z '*.nix' | xargs -0r $(DEV) $(NIXFMT) --check

.PHONY: typos
typos: ## Check spelling in code and docs (not the minified mockup page)
	$(DEV) typos --exclude docs/tui-mockup.html

.PHONY: lint
lint: lint-go lint-nix lint-actions ## Run all linters (Go, Nix, GitHub Actions)

.PHONY: lint-go
lint-go: ## golangci-lint, with the depguard structure rules
	$(DEV) $(GOLANGCI) run ./...

.PHONY: lint-nix
lint-nix: ## statix (anti-patterns) and deadnix (unused code)
	$(DEV) statix check -o errfmt .
	$(DEV) deadnix --fail .

.PHONY: lint-actions
lint-actions: ## actionlint (syntax) and zizmor (security) on the workflows
	$(DEV) actionlint
	$(DEV) zizmor --offline --quiet .github/workflows

.PHONY: fix
fix: ## Apply every automatic fix: lint fixes, format, spelling, tidy modules
	$(DEV) $(GOLANGCI) run --fix ./...
	$(DEV) $(GOLANGCI) fmt
	$(DEV) statix fix .
	$(DEV) deadnix --edit .
	git ls-files -z '*.nix' | xargs -0r $(DEV) $(NIXFMT)
	$(DEV) typos --write-changes
	$(DEV) $(GO) mod tidy
	$(DEV) $(GO) mod tidy -modfile=go.tool.mod
	@echo "Review the changes with 'git diff' before you commit."

.PHONY: vet
vet: ## Run go vet
	$(DEV) $(GO) vet ./...

.PHONY: vuln
vuln: ## Check dependencies for known vulnerabilities
	$(GOTOOL) govulncheck ./...

.PHONY: audit
audit: vuln ## Supply chain checks (govulncheck)

.PHONY: tidy
tidy: ## Tidy go.mod and go.tool.mod
	$(DEV) $(GO) mod tidy
	$(DEV) $(GO) mod tidy -modfile=go.tool.mod

.PHONY: tidy-check
tidy-check: ## Fail if go.mod or go.tool.mod are not tidy
	$(call unchanged,$(DEV) $(GO) mod tidy && $(DEV) $(GO) mod tidy -modfile=go.tool.mod,modules not tidy. Run 'make tidy' and commit the result.)

##@ Tests
.PHONY: test
test: ## Unit tests (RUN=regex to filter)
	$(GOTESTSUM) -- $(if $(RUN),-run '$(RUN)') $(TEST_FLAGS) ./...

.PHONY: test-race
test-race: ## Tests with the race detector
	CGO_ENABLED=1 $(GOTESTSUM) -- -race $(TEST_FLAGS) ./...

.PHONY: cover
cover: ## Coverage report in coverage.html
	$(GOTESTSUM) -- -coverprofile=coverage.out -covermode=atomic ./...
	$(DEV) $(GO) tool cover -func=coverage.out | tail -n 1
	$(DEV) $(GO) tool cover -html=coverage.out -o coverage.html

##@ Docs
TAPES := $(filter-out docs/demo/theme.tape,$(wildcard docs/demo/*.tape))

.PHONY: demo
demo: ## Record each docs/demo/*.tape to a gif (vhs and the font from nixpkgs)
	$(MAKE) build LOWPRIO=0 VERSION="$$(cat internal/version/VERSION)"
	ln -sfn "$$(nix build --no-link --print-out-paths nixpkgs#jetbrains-mono)/share/fonts" /tmp/gowall-demo-fonts
	PATH="$(CURDIR)/$(BIN_DIR):$$PATH" FONTCONFIG_FILE="$(CURDIR)/docs/demo/fonts.conf" \
	  nix shell nixpkgs#vhs -c bash -ec 'for t in "$$@"; do vhs "$$t"; done' _ $(TAPES)
	rm -rf /tmp/gowall-demo /tmp/gowall-demo-fonts /tmp/gowall-demo-fonts-cache

##@ Nix
.PHONY: nix-build
nix-build: ## Build the Nix package (result/bin/gowall)
	nix build .#default -L

.PHONY: nix-check
nix-check: ## Run nix flake check
	nix flake check -L

.PHONY: nix-vendor-hash
nix-vendor-hash: ## Write the new vendorHash into nix/package.nix after go.mod changes
	sed -i 's|vendorHash = "sha256-[^"]*";|vendorHash = lib.fakeHash;|' nix/package.nix
	hash=$$(nix build .#default --no-link 2>&1 | sed -n 's/^ *got: *//p' || true)
	if [[ -z $$hash ]]; then git checkout nix/package.nix; echo "vendorHash unchanged"; exit 0; fi
	sed -i "s|vendorHash = lib.fakeHash;|vendorHash = \"$$hash\";|" nix/package.nix
	echo "vendorHash = $$hash"

##@ Release
.PHONY: snapshot
snapshot: ## Build archives, .deb, .rpm and pacman packages locally in dist/ (no publish)
	$(call need,goreleaser)
	$(DEV) goreleaser release --snapshot --clean

.PHONY: release
release: ## Publish a draft GitHub release for the current v* tag (the release workflow runs it)
	$(call need,goreleaser)
	$(DEV) goreleaser release --clean

##@ Aggregate
.PHONY: quick
quick: ## No-compile checks: tidy modules, format, spelling (serial: they compare the tree)
	$(MAKE) -j1 tidy-check fmt-check typos

.PHONY: check
check: ## Merge gate: quick, then vet, lint, test, build in parallel (what CI's check job runs)
	$(MAKE) quick
	$(MAKE) -j4 --output-sync=target vet lint test build

.PHONY: ci
ci: check test-race vuln ## What the CI check and race jobs run

.PHONY: check-full
check-full: ci nix-check ## Everything, including the Nix package build and its tests

.PHONY: clean
clean: ## Remove build output
	rm -rf $(BIN_DIR) $(DIST_DIR) coverage.out coverage.html result
