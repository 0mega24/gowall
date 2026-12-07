# gowall

One wallpaper in, a whole desktop of colours out.

gowall turns an image into 16 ANSI colours, a background, a foreground and named extras through a
config you build once. A colour of a given character always lands in the same slot, so every
wallpaper gives a theme with the same contrast and meaning. Templates write it into your apps.

![gowall apply -n previews the files for lake.png, then gowall apply writes the alacritty and kitty colour files and prints the include lines to add](docs/demo/apply.gif)

## Install

| From | How |
|---|---|
| Nix flake | `nix profile install github:0mega24/gowall`, or the `programs.gowall` NixOS and home-manager modules (`nixosModules.default`, `homeManagerModules.default`) |
| Arch (AUR) | `gowall` ([PKGBUILD](packaging/aur/PKGBUILD)) |
| Release | deb, rpm, pacman package or tarball from the [releases](https://github.com/0mega24/gowall/releases) page |
| Go | `go install github.com/0mega24/gowall/v3/cmd/gowall@latest` (no examples; copy `examples/` to `$HOME/.local/share/gowall/examples`) |

The packages install the example configs and templates to `/usr/share/gowall/examples`.

## Quick start

```sh
gowall init --templates alacritty,kitty     # copy the ansi16 config and two templates
gowall apply $HOME/Pictures/lake.png         # write the colour files; prints the include lines
gowall restore                               # undo the last apply
```

![gowall init copies the config and templates, then gowall init --list compares the examples with your copies](docs/demo/init.gif)

![gowall restore puts back the files of the last apply](docs/demo/restore.gif)

`gowall apply -n` shows the planned writes first. Each apply keeps backups and a journal, and
`gowall restore` puts the previous files back. Your files are in `$XDG_CONFIG_HOME/gowall`
(`gowall config path`).

## The workshop

`gowall tui [image]` opens the config on a wallpaper. Each change regenerates the colours at once.

![The workshop steps merge_distance, tunes the red slot, shows the palette, the preview and a template diff, then saves and applies](docs/demo/tui.gif)

| Tab | Does |
|---|---|
| 1 Config | Step a value with `←` `→` or type it; the side pane explains the stage and its effect |
| 2 Adjust | Tune each slot: lightness, chroma, hue, pull strength, pin, reference, reset |
| 3 Palette | Every output colour with its hex; `enter` copies it |
| 4 Templates | Enable templates; show the rendered file, the source, or a diff against the file on disk |
| 5 Preview | A sample terminal session in the dark and light variants; `m` switches |

`?` shows the keys of the tab. `ctrl+s` saves the config (the old one stays as `config.toml.bak`),
`A` reviews and applies, `q` quits.

## Config

One TOML file, `$XDG_CONFIG_HOME/gowall/config.toml`. Its sections follow the generation order:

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
gowall plugin add https://github.com/0mega24/gowall/blob/rewrite/examples/templates/waybar.tmpl \
  --name waybar --target '$HOME/.config/waybar/gowall.css'
```

```toml
[plugins.waybar]
source = "https://github.com/0mega24/gowall/blob/rewrite/examples/templates/waybar.tmpl"
target = "$HOME/.config/waybar/gowall.css"
enabled = true
```

![gowall plugin add pins the waybar template, then gowall plugin list shows it cached](docs/demo/plugin.gif)

`gowall.lock` beside the config pins each plugin to a commit and a SHA-256. `apply` reads only
the verified cache and never uses the network. `plugin update` shows the upstream diff and moves
the lock with `--yes`; `plugin fetch` fills the cache again from the lock on a new machine.

## Wallpaper script

```sh
#!/bin/sh
# set-wallpaper <image>: set the wallpaper and theme the desktop.
swaybg -m fill -i "$1" &
gowall apply "$1" || echo "gowall apply failed ($?)" >&2
```

Without `-v`, `apply` prints the warnings as one line on stderr.

## Commands

| Command | Does |
|---|---|
| `init` | Copy the example config and templates (`--list`, `--config`, `--templates`) |
| `generate <image>` | Print the colours and their diagnostics (`--json`) |
| `apply <image>` | Write the enabled templates (`-n` dry run, `-v` all diagnostics) |
| `restore` | Undo the last apply |
| `tui [image]` | The workshop |
| `template list`, `template render` | Inspect templates |
| `config path`, `config check` | Inspect the config |
| `plugin add\|list\|update\|fetch\|remove` | Manage plugins |
| `completion <shell>`, `version` | Shell completion, version |

| Exit code | Means |
|---|---|
| 0 | Done |
| 1 | Error |
| 2 | Usage error |
| 3 | Restore conflict: a file changed after the apply; nothing was restored |
| 4 | Partial apply: some files were written before the error; `gowall restore` undoes them |

## Build

```sh
make build          # with Nix: ./bin/gowall
make check          # the merge gate
make help           # every target
```

Without Nix: Go 1.27 or newer, `go build -o gowall ./cmd/gowall`.

## License

Apache License 2.0. See [LICENSE](LICENSE).
