<p align="center">
  <b>One wallpaper in, a whole desktop of colours out.</b><br>
  gowall turns an image into 16 ANSI colours, a background, a foreground and named extras<br>
  through a config you build once. Templates write them into your apps.
</p>

<p align="center">
  <a href="https://github.com/0mega24/gowall/actions/workflows/ci.yml"><img alt="CI" src="https://img.shields.io/github/actions/workflow/status/0mega24/gowall/ci.yml?branch=main&style=flat-square&label=CI&labelColor=141126"></a>
  <a href="CHANGELOG.md"><img alt="status: v3 pre-release" src="https://img.shields.io/badge/status-v3%20pre--release-ca9561?style=flat-square&labelColor=141126"></a>
  <a href="go.mod"><img alt="Go 1.27" src="https://img.shields.io/badge/Go-1.27-72bbdf?style=flat-square&logo=go&logoColor=white&labelColor=141126"></a>
  <a href="https://github.com/0mega24/golor"><img alt="colour: golor" src="https://img.shields.io/badge/colour-golor-529cbe?style=flat-square&labelColor=141126"></a>
  <a href="#license"><img alt="license: Apache-2.0" src="https://img.shields.io/badge/license-Apache--2.0-68949d?style=flat-square&labelColor=141126"></a>
</p>

<p align="center">
  <a href="#why-gowall">Why gowall</a>
  &nbsp;&nbsp;|&nbsp;&nbsp;
  <a href="#install">Install</a>
  &nbsp;&nbsp;|&nbsp;&nbsp;
  <a href="#quick-start">Quick start</a>
  &nbsp;&nbsp;|&nbsp;&nbsp;
  <a href="#the-workshop">Workshop</a>
  &nbsp;&nbsp;|&nbsp;&nbsp;
  <a href="#config">Config</a>
  &nbsp;&nbsp;|&nbsp;&nbsp;
  <a href="#templates">Templates</a>
  &nbsp;&nbsp;|&nbsp;&nbsp;
  <a href="#plugins">Plugins</a>
  &nbsp;&nbsp;|&nbsp;&nbsp;
  <a href="#contributing">Contributing</a>
</p>

> [!NOTE]
> gowall 3 is a full rewrite. Configs and templates from version 2 do not load: start again with
> `gowall init`. Commands and config can still change before the 3.0 tag.

<p align="center">
  <img alt="gowall apply -n previews the files for lake.png, then gowall apply writes the alacritty and kitty colour files and prints the include lines to add" src="docs/demo/apply.gif" width="100%">
</p>

## Why gowall

Most wallpaper themers take the most common colours of an image and put them in the slots in
order. The next wallpaper gives a theme where red is grey, text has no contrast, or two slots
look the same.

gowall pairs each colour of the image with the slot it suits: a colour of a given character always
lands in the same slot. Your config sets a reference for each slot and how far a colour may move
toward it, then contrast and distinctness rules finish the job. So every wallpaper gives a theme
with the same contrast and meaning, and your apps stay readable.

- `gowall apply` writes the files of all enabled templates in one step, with backups and a journal.
  `gowall restore` puts the previous files back.
- `gowall tui` shows each change to the config on the wallpaper at once.
- Templates and base configs from GitHub are pinned to a commit and a SHA-256. `apply` never uses
  the network.

## Install

### Nix

```sh
nix run github:0mega24/gowall -- version   # try it
nix profile install github:0mega24/gowall  # install it
```

<details>
<summary>Home Manager module</summary>

```nix
# flake.nix
inputs.gowall = {
  url = "github:0mega24/gowall";
  inputs.nixpkgs.follows = "nixpkgs";
};

# a Home Manager module with access to inputs
imports = [ inputs.gowall.homeManagerModules.default ];
programs.gowall.enable = true;
```

See the [module options](nix/hm-module.nix).

</details>

<details>
<summary>NixOS module</summary>

With the same flake input:

```nix
imports = [ inputs.gowall.nixosModules.default ];
programs.gowall.enable = true;
```

See the [module options](nix/nixos-module.nix).

</details>

### Arch (AUR)

The [`gowall`](packaging/aur/PKGBUILD) package builds the release from source.

### Packages

Each `v*` tag creates a draft GitHub release with .deb, .rpm and pacman packages and tarballs for
Linux (amd64 and arm64), with shell completions. A maintainer checks and publishes the draft.
Download the file from the [releases page](https://github.com/0mega24/gowall/releases), then:

```sh
sha256sum --check --ignore-missing checksums.txt   # check the download first
sudo apt install ./gowall_*_amd64.deb              # Debian, Ubuntu
sudo dnf install ./gowall-*.x86_64.rpm             # Fedora, RHEL
sudo pacman -U ./gowall-*-x86_64.pkg.tar.zst       # Arch, Artix
```

The packages install the example configs and templates to `/usr/share/gowall/examples`.

### Go

```sh
go install github.com/0mega24/gowall/v3/cmd/gowall@latest   # needs Go 1.27
```

`go install` gives no examples: copy `examples/` to `$HOME/.local/share/gowall/examples`.

### From source

```sh
git clone https://github.com/0mega24/gowall && cd gowall
make build && ./bin/gowall version   # enters the Nix dev shell when needed
make install                         # to $HOME/.local (PREFIX=... to change), with the examples
nix build                            # or: the Nix package in result/bin/gowall
```

Without Nix, `make build DEV=` uses the Go on your PATH.

## Quick start

```sh
gowall init --templates alacritty,kitty     # copy the ansi16 config and two templates
gowall apply -n $HOME/Pictures/lake.png      # show the files it would write
gowall apply $HOME/Pictures/lake.png         # write them; prints the include lines
gowall restore                               # undo the last apply
```

Your files are in `$XDG_CONFIG_HOME/gowall` (`gowall config path`).

<p align="center">
  <img alt="gowall init copies the config and templates, then gowall init --list compares the examples with your copies" src="docs/demo/init.gif" width="100%">
</p>

### See the colours first

`gowall generate <image>` prints the colours and the notes of each stage, and writes nothing.
Add `--json` for scripts.

<p align="center">
  <img alt="gowall generate prints the colours for an image with their diagnostics" src="docs/demo/generate.gif" width="100%">
</p>

### Undo an apply

Each apply keeps backups and a journal. `gowall restore` puts the previous files back, and stops
without a change if a file changed after the apply.

<p align="center">
  <img alt="gowall restore puts back the files of the last apply" src="docs/demo/restore.gif" width="100%">
</p>

### Set it with your wallpaper

```sh
#!/bin/sh
# set-wallpaper <image>: set the wallpaper and theme the desktop.
swaybg -m fill -i "$1" &
gowall apply "$1" || echo "gowall apply failed ($?)" >&2
```

Without `-v`, `apply` prints the warnings as one line on stderr.

## The workshop

`gowall tui [image]` opens the config on a wallpaper. Each change regenerates the colours at once.
Press `?` to see the keys of the tab.

<p align="center">
  <img alt="The workshop steps merge_distance, tunes the red slot, shows the palette, the preview and a template diff, then saves and applies" src="docs/demo/tui.gif" width="100%">
</p>

| Tab | Does |
|---|---|
| 1 Config | Step a value with `←` `→` or type it; the side pane explains the stage and its effect |
| 2 Adjust | Tune each slot: lightness, chroma, hue, pull strength, pin, reference, reset |
| 3 Palette | Every output colour with its hex; `enter` copies it |
| 4 Templates | Enable templates; show the rendered file, the source, or a diff against the file on disk |
| 5 Preview | A sample terminal session in the dark and light variants; `m` switches |

`ctrl+s` saves the config (the old one stays as `config.toml.bak`), `A` reviews and applies, `q`
quits.

## Config

One TOML file, `$XDG_CONFIG_HOME/gowall/config.toml`. Its sections follow the generation order.
Unknown keys are errors.

| Section | Sets |
|---|---|
| `extends` | A base config: a file, or a pinned GitHub link |
| `[process]` | Extraction: algorithm, candidates, seed, sample size, merge distance |
| `[pairing]` | How far a candidate moves to its slot reference |
| `[blanket]`, `[brights]` | Lightness, chroma and hue offsets for all slots, and for bright slots |
| `[context]` | Minimum contrast and distinctness |
| `[slots.<name>]` | Per slot: reference, strength, adjust, locks, pin |
| `[colors.<name>]` | Named extra colours |
| `[templates]` | Enabled templates and their targets |
| `[plugins.<name>]` | Pinned GitHub templates and configs |
| `[appearance]` | `mode`: `auto` follows the desktop, or `dark`, `light` |

`gowall config check` validates the file and prints the effective config.

## Templates

A template is a Go template in `$XDG_CONFIG_HOME/gowall/templates/<name>.tmpl` with a TOML
header:

```
{{/* gowall
name = "kitty"
description = "Kitty colours as an include file"
target = "$XDG_CONFIG_HOME/kitty/gowall.conf"
include = 'add to kitty.conf: include gowall.conf'
requires = ["ansi", "special"]
*/}}
background {{.bg.hex}}
foreground {{.fg.hex}}
{{range $i, $c := .ansi.list}}color{{$i}} {{$c.hex}}
{{end}}
```

Data: `.bg`, `.fg`, `.ansi.<slot>` and `.ansi.list`, `.tones` (8), `.colors.<name>`,
`.candidates`, `.mode`, `.image`. Each colour has `hex`, `hex_raw`, `rgb`, `r`, `g`, `b`.

`gowall template list` shows the templates and their targets.
`gowall template render <name> <image>` prints one without writing it.

## Plugins

A plugin is a template or base config pinned from GitHub:

```sh
gowall plugin add https://github.com/0mega24/gowall/blob/main/examples/templates/waybar.tmpl \
  --name waybar --target '$HOME/.config/waybar/gowall.css'
```

```toml
[plugins.waybar]
source = "https://github.com/0mega24/gowall/blob/main/examples/templates/waybar.tmpl"
target = "$HOME/.config/waybar/gowall.css"
enabled = true
```

<p align="center">
  <img alt="gowall plugin add pins the waybar template, then gowall plugin list shows it cached" src="docs/demo/plugin.gif" width="100%">
</p>

`gowall.lock` beside the config pins each plugin to a commit and a SHA-256. `apply` reads only
the verified cache and never uses the network. `plugin update` shows the upstream diff and moves
the lock with `--yes`; `plugin fetch` fills the cache again from the lock on a new machine.

## Commands

| Command | Does |
|---|---|
| `gowall init` | Copy the example config and templates (`--list`, `--config`, `--templates`) |
| `gowall generate <image>` | Print the colours and their diagnostics (`--json`) |
| `gowall apply <image>` | Write the enabled templates (`-n` dry run, `-v` all diagnostics) |
| `gowall restore` | Undo the last apply |
| `gowall tui [image]` | The workshop |
| `gowall template list`, `template render` | Inspect templates |
| `gowall config path`, `config check` | Inspect the config |
| `gowall plugin add\|list\|update\|fetch\|remove` | Manage plugins |
| `gowall completion <shell>`, `version` | Shell completion, version |

| Exit code | Means |
|---|---|
| 0 | Done |
| 1 | Error |
| 2 | Usage error |
| 3 | Restore conflict: a file changed after the apply; nothing was restored |
| 4 | Partial apply: some files were written before the error; `gowall restore` undoes them |

## Contributing

Use `nix develop` or direnv; the Makefile enters the dev shell when needed.

```sh
make build       # bin/gowall
make test        # unit and testscript tests
make check       # the merge gate: what CI runs
make demo        # record the README gifs again (vhs)
make snapshot    # release packages in dist/, nothing published
make help        # every target
```

Read [CONTRIBUTING.md](CONTRIBUTING.md) and [AGENTS.md](AGENTS.md) for the repo rules.
Commit titles use Conventional Commits. User-visible changes go in [CHANGELOG.md](CHANGELOG.md).
A `v*` tag runs the release workflow, which makes a draft GitHub release; publish it after you
read it.

## License

Apache License 2.0. See [LICENSE](LICENSE).

**AI use.** gowall 3 is written with the help of Claude, an AI coding assistant made by Anthropic.
The author directs the work, reviews each change for function and intent, and decides what goes
in.
