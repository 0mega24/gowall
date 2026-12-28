# Templates

A template turns the colours into a file for one app. You can use the examples or write your own.

## The examples

| Name | Writes, below `$XDG_CONFIG_HOME` |
|---|---|
| `alacritty` | `alacritty/gowall.toml` |
| `foot` | `foot/gowall.ini` |
| `ghostty` | `ghostty/themes/gowall` |
| `gtk` | `gtk-3.0/gowall.css`, for GTK 3 and 4 |
| `kitty` | `kitty/gowall.conf` |
| `rofi` | `rofi/colors.rasi` |
| `shell` | `gowall/colors.sh`, exports `GOWALL_BG`, `GOWALL_FG`, `GOWALL_COLOR0` to `GOWALL_COLOR15` |
| `waybar` | `waybar/gowall.css` |

Choose them when you make the config with `gowall init --templates`. To add one later, copy the
file into `$XDG_CONFIG_HOME/gowall/templates` and add its name to the config:

```toml
[templates]
enabled = ["kitty", "waybar"]

[templates.targets]   # optional: another path for one template
waybar = "$HOME/.config/waybar/colors.css"
```

`gowall template list` shows your templates, their targets and if they are on.
`gowall template render kitty lake.png` prints one without writing it.

## Write your own

A template is a [Go template](https://pkg.go.dev/text/template) in
`$XDG_CONFIG_HOME/gowall/templates/<name>.tmpl`. It starts with a TOML header:

```text title="kitty.tmpl"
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

`name` must be the file name without `.tmpl`. A target can use only `$HOME` and
`$XDG_CONFIG_HOME`. `include` is the line that `apply` prints when it makes the file. `requires`
can name `ansi`, `special`, `tones`, `candidates` and `colors.<name>`.

## Data

| Value | Is |
|---|---|
| `.bg`, `.fg` | Background and foreground |
| `.ansi.red`, `.ansi.bright_blue`, ... | One of the 16 slots |
| `.ansi.list` | The 16 slots in order |
| `.tones` | 8 steps from background to foreground |
| `.colors.<name>` | A [named extra colour](config.md#named-extra-colours) |
| `.candidates` | Colours found in the image, largest share first; each has `share` |
| `.mode` | `dark` or `light` |
| `.image` | The file name of the image |

Each colour has `hex`, `hex_raw` (no `#`), `rgb` (`"r, g, b"`), `r`, `g` and `b`.
`{{alpha .bg 0.9}}` gives `#rrggbbaa`.
