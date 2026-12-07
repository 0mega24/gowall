# gowall v3 design

One command that themes the whole desktop from a wallpaper, the same way every time.

gowall turns one image into a full set of desktop colours through a config you build once. A
colour of a given character always lands in the same slot, so contrast and meaning hold from one
wallpaper to the next. The engine is a pure, inspectable function. Only one small layer writes
files, and every write can be undone.

v3 is a ground-up rewrite. No code carries over from v1 or the v2 draft. The rules below started
from the v2 decisions and are open to change through a decision record. TUI screens and the full
flow: the v3 TUI mockups (artifact, linked from the session notes in docs/progress.md).

## What it is, and what it is not

The workflow in the maintainer's words: "you take an image in, choose how you process it, get a set
of colors and then you build the themes using those colors." And: "for any image you put in, the
same vibe of color ends up in the same spots, so contrast and context is retained."

So gowall is a mapping you own. The config says what `red` means to you, how strongly each image
may bend that meaning, how brights relate to normals, and how much contrast you need. Each new
wallpaper goes through that mapping. The result is 16 ANSI colours, background and foreground, and
any named extras the templates ask for, in a dark and a light variant.

Two modes of use. Most of the time it runs headless: the wallpaper script calls
`gowall apply <image>`, and every themed app changes. Now and then you build or tune the mapping
in the TUI. The command line is the product; the TUI is the workshop.

Not in scope: setting wallpapers, watching folders, a daemon, comparing several images side by
side, learning taste. Sharing happens through plugins (below).

## Five rules

1. **Generation is a pure function.** Image plus recipe gives a theme. Same image, same config,
   same seed: the same bytes out, on any machine.
2. **Reading and writing are different commands.** `generate`, `template render` and `apply -n`
   never touch user files. `apply` is the one write boundary; `restore` is its inverse.
3. **Everything is inspectable.** Each slot carries a trace of its colour after every stage, and
   stages add diagnostics. Nothing is fixed silently.
4. **golor does the maths, gowall owns the opinions.** Conversions, distances, contrast and
   extraction come from golor. Slot references, pull, stage order, light/dark policy and templates
   are gowall's.
5. **User files are protected.** gowall writes files it owns (include files), backs up anything
   else it touches, journals every apply, and refuses to restore over a file edited since.

## Structure

Module `github.com/0mega24/gowall/v3`. Imports go one way: `internal/cli` and `internal/tui` call
`engine`; `engine` calls `theme`, `config` and the internal helpers; `theme` calls only golor and
`internal/assign`. Public types are gowall's own (no re-exported golor or internal types).

| Package | Owns | Must not |
|---|---|---|
| `theme` | recipe types, slot names, the 9 stages, trace, diagnostics, `Generate` | read files, look at the environment, know templates |
| `config` | config TOML: strict parse, defaults, validate, encode, atomic save, `extends` | generate colours, write targets |
| `engine` | image loading, light/dark choice, template planning, apply, restore | hold UI state, print |
| `internal/assign` | unique matching of slots to candidates at least total ΔE | know what a slot means |
| `internal/templates` | header parsing, loading from the config folder and plugin cache, rendering | write files |
| `internal/transaction` | backups, per-file atomic writes, journal, conflict-aware restore | decide what to write |
| `internal/plugins` | GitHub links to pinned commits, fetch, sha256, `gowall.lock`, cache | touch the network during apply, generate or tui |
| `internal/appearance` | read `color-scheme` from the XDG desktop portal | fail an apply without a session bus |
| `internal/cli` | cobra commands, flags, exit codes, text and JSON reports | contain colour logic |
| `internal/tui` | Bubble Tea v2 model and the five tabs | call golor or write files directly |

`engine.New` takes the config path, state folder and cache folder as arguments. Every operation
that can block takes a `context.Context` first.

## The pipeline: nine fixed stages

| Stage | What happens | Config |
|---|---|---|
| 1 extract | golor KMeans, MedianCut or Octree on the downscaled image gives candidates | `[process]` |
| 2 filter | candidates closer than `merge_distance` (OKLab ΔE) merge; the more frequent stays | `merge_distance` |
| 3 match | each slot reference gets a distinct candidate, least total ΔE; reuse only when too few, flagged | `slots.*.reference` |
| 4 pull | hue moves toward the reference by strength; lightness and chroma by strength × tone_pull | `strength`, `tone_pull` |
| 5 blanket | one global OKLCH shift: lightness offset, relative chroma, hue rotation | `[blanket]` |
| 6 per-slot | slot deltas, then absolute channel locks | `adjust`, `lock_*` |
| 7 relate | brights derive from their normal slot with Brights tuning, then the slot's own adjust and locks; extras derive with `from` | `[brights]`, `[colors.*]` |
| 8 context | per variant, lightness only: contrast against bg; normal and bright move together | `[context]` |
| 9 pin | exact pins overwrite last; a pin that fails contrast warns but never changes | `pin` |

Light and dark come from the same matches. The light variant swaps bg and fg, then the context
stage fits lightness against the new background. golor's extraction should return each colour's
share of the image, so gowall never scans the image twice (golor change, before v3 needs it).

## Config

One TOML file, `$XDG_CONFIG_HOME/gowall/config.toml`. Sections follow the stages. Every key is
optional with a documented default; unknown keys are errors. `gowall config check` prints the
effective values.

```
extends      another config: a file, or a GitHub link (a plugin)
[process]    algorithm, candidates, seed, sample_size, merge_distance
[pairing]    strength, tone_pull
[blanket]    lightness, chroma, hue
[brights]    how bright_* derive from their normal slot
[context]    foreground_contrast = 4.5, ansi_contrast = 3.0, min_distinct
[slots.red]  reference, strength, adjust, lock_*, pin
[colors.x]   named extras: from a slot, or with their own reference
[templates]  enabled = ["alacritty", ...], targets
[plugins.x]  source = GitHub link, target, enabled
[appearance] mode = "auto" | "dark" | "light"
```

Two ways to make a config: start from an example (`ansi16.toml`, `xterm.toml`), copied with
`gowall init` or used through `extends`; or `gowall config capture wall.png`, which saves an
image's output colours as the references. Saves are atomic and keep a `.bak`.

## Templates, examples and integrations

A template is a Go `text/template` file with a TOML header in a leading template comment. The
header names the template, the include line for the app's own config, and the colour sets it
needs. The declared needs decide which sets gowall builds. Data is named, never numbered
(`.bg`, `.fg`, `.ansi.red`, `.colors.selection`, `.candidates`), each colour with `.hex`, `.rgb`,
`.r .g .b` and an `alpha` helper. A missing key is a render error.

**No builtins, only examples.** The binary embeds no templates and no configs. Packages install
examples as plain files in `$PREFIX/share/gowall/examples`. `gowall init` copies the ones you pick
into the config folder; after that they are your files, and deleting one removes that template.
gowall reads only the config folder and the plugin cache. `gowall init --list` shows the examples
and which copies differ. With no config, gowall says so and points to `gowall init`.

**Include files where possible.** gowall writes a file it owns (`alacritty/gowall.toml`) and the
app's main config imports it. A whole config is overwritten only when the app has no import, and
then only with a backup. Each integration has a test that renders it and parses the result.

## Plugins

Any file gowall reads, a template or a config to extend, can be a GitHub link. A plugin is that
link plus where its output goes.

```toml
extends = "https://github.com/someone/dots/blob/main/gowall/soft.toml"

[plugins.waybar]
source  = "https://github.com/someone/dots/blob/main/gowall/waybar.css.tmpl"
target  = "$HOME/.config/waybar/gowall.css"   # yours, never the plugin's
enabled = true
```

- Plugins are data (templates and TOML), never code. Template helpers have no file, environment
  or process access.
- Only `gowall plugin add`, `gowall plugin update` and `gowall plugin fetch` use the network.
  `apply`, `generate` and the TUI read the cache, so the wallpaper script works offline.
- `gowall.lock` next to the config pins the commit and sha256 of every source; a branch link is
  resolved when added. A mismatch stops gowall. The cache (`$XDG_CACHE_HOME/gowall/plugins`) can
  be rebuilt from the lock.
- The target comes from the user's config. The first apply that writes a new plugin target lists
  it in the apply dialog. `update` shows a diff before the lock moves.
- A linked config may not set `[templates]`, `[plugins]` or a local `extends` (only another
  locked link). `[plugins]` is allowed only in the root config, so targets come from the user's
  files and `plugin remove` edits the file that holds the entry.
- Folder links (packs) are planned. For now, add each file with a GitHub blob link.
- Commands: `gowall plugin add <link> [--name n] [--target path]`, `list`,
  `update [n] [--yes]`, `fetch`, `remove n`.

## Apply and restore

`gowall apply <image>` generates, renders every enabled template, plans the writes, then writes
each target through a temp file and rename, after backing up the old content. A journal records
progress, so an interrupted apply is found on the next run. `gowall restore` undoes the last apply
and stops if a file was edited since. Exit codes are a script contract: 0 ok, 1 error with nothing
written, 2 usage, 3 restore conflict, 4 partial apply. Data on stdout, diagnostics on stderr, no
colour for pipes and `NO_COLOR`.

## TUI

Five tabs on a fixed 80×24 frame: tabs (row 1), the live output strip (row 2), the stage strip
(row 3), a 17-row body with fixed pane widths, one status line and one key line. `?` opens a
centred key list for the current tab. Keyboard only; no sliders, image previews or Nerd Fonts.

| Tab | Stages | Job |
|---|---|---|
| Config | extract, filter | image, algorithm, seed, candidates, merge distance |
| Adjust | match to pin | references, strength, blanket and per-slot tuning, per-stage trace |
| Palette | output | every slot, bg/fg, extras, candidates, template names |
| Templates | render, plan | enable, rendered/source/diff, apply |
| Preview | both variants | dark and light samples side by side |

## Tooling and delivery

- Plain Go, `CGO_ENABLED=0`, one static binary. Stack: docs/decisions/0001-v3-rewrite.md.
- Make verbs per the project standard; `make check` is the merge gate and what CI runs.
- Nix flake: package (checkPhase runs the tests), dev shell, NixOS and home-manager modules.
- GoReleaser + nFPM: tarballs, deb, rpm, pacman; examples to `/usr/share/gowall/examples`.
  A source PKGBUILD for the AUR comes with the first release.
- CI on GitHub-hosted runners (public repo).

## First milestones

1. Skeleton: this tree, `gowall version`, green `make check` and `nix flake check`.
2. Prove the core claim: one config, three very different wallpapers, a test that each slot keeps
   its character. Before any TUI or template work.
3. Config, examples and `gowall init`; templates and apply/restore; plugins; TUI; release.

Open questions: does the 9-stage order hold up; is the light variant a bg/fg swap or its own
pairing; which apps come first; does the TUI keep five tabs.

## Locked project structure

This tree is the only allowed layout. `internal/layout_test.go` enforces the top level and the
`internal/` directories; depguard (`.golangci.yml`) enforces the import rules.

```
.
|-- .github/             # workflows (GitHub-hosted runners), issue and PR templates
|-- cmd/gowall/          # main only
|-- theme/               # public: pure generation (planned)
|-- config/              # public: config file (planned)
|-- engine/              # public: orchestration and effects (planned)
|-- internal/
|   |-- appearance/      # desktop portal colour-scheme (planned)
|   |-- assign/          # unique slot matching (planned)
|   |-- cli/             # cobra commands
|   |-- plugins/         # GitHub sources, lock, cache (planned)
|   |-- templates/       # template loading and rendering (planned)
|   |-- transaction/     # backups, journal, restore (planned)
|   |-- tui/             # Bubble Tea v2 (planned)
|   |-- version/         # build version
|   `-- layout_test.go   # locks this tree
|-- examples/            # example templates and configs, installed to share/gowall/examples
|-- nix/                 # package, dev shell, NixOS and home-manager modules
|-- docs/                # DESIGN.md, decisions/, briefs/, progress, known issues, routing
|-- flake.nix, flake.lock, Makefile, go.mod, go.sum, go.tool.mod, go.tool.sum
|-- .golangci.yml, .goreleaser.yaml, .editorconfig, .envrc, .gitignore
`-- AGENTS.md, CLAUDE.md, README.md, CHANGELOG.md, CONTRIBUTING.md, SECURITY.md, LICENSE
```
