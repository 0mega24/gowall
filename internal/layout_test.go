package internal_test

import (
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
)

// topLevel and internalDirs are the allowlist of the "Locked project structure" in
// docs/DESIGN.md. Change that section first, then these lists, in the same commit.
var (
	topLevel = []string{
		".editorconfig", ".envrc", ".github", ".gitignore", ".golangci.yml", ".goreleaser.yaml",
		"AGENTS.md", "CHANGELOG.md", "CLAUDE.md", "CONTRIBUTING.md", "LICENSE", "Makefile", "README.md",
		"SECURITY.md",
		"cmd", "config", "docs", "engine", "examples", "flake.lock", "flake.nix", "go.mod", "go.sum",
		"go.tool.mod", "go.tool.sum", "internal", "nix", "packaging", "theme",
	}
	internalDirs = []string{
		"appearance", "assign", "cli", "plugins", "templates", "transaction", "tui", "version",
	}
)

// trackedFiles lists the files that git tracks or would track (git add), relative to the repo root.
// The test skips outside a git checkout, for example in the Nix build sandbox.
func trackedFiles(t *testing.T) []string {
	t.Helper()
	touchDirs(t)
	out, err := exec.Command("git", "-C", "..", "ls-files", "--cached", "--others", "--exclude-standard").Output()
	if err != nil {
		t.Skipf("not a git checkout (%v); the layout check runs in make check and CI", err)
	}
	return strings.Split(strings.TrimSpace(string(out)), "\n")
}

func TestTopLevelLayout(t *testing.T) {
	for _, f := range trackedFiles(t) {
		top, _, _ := strings.Cut(f, "/")
		if !slices.Contains(topLevel, top) {
			t.Errorf("%s: top-level entry %q is not in the locked structure (docs/DESIGN.md)", f, top)
		}
	}
}

func TestInternalLayout(t *testing.T) {
	for _, f := range trackedFiles(t) {
		rest, ok := strings.CutPrefix(f, "internal/")
		if !ok {
			continue
		}
		dir, _, isDir := strings.Cut(rest, "/")
		if isDir && !slices.Contains(internalDirs, dir) {
			t.Errorf("%s: internal/%s is not in the locked structure (docs/DESIGN.md)", f, dir)
		}
	}
}

// touchDirs reads the checked directories. go test caches a result by the files and directories
// that the test itself opens, not by what the git subprocess reads, so a new entry must change a
// directory that the test opened.
func touchDirs(t *testing.T) {
	t.Helper()
	for _, d := range []string{"..", "."} {
		if _, err := os.ReadDir(d); err != nil {
			t.Fatal(err)
		}
	}
}
