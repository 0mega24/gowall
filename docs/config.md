# Config

One TOML file, `$XDG_CONFIG_HOME/gowall/config.toml`, decides how an image becomes colours.
`gowall init` makes it. The sections follow the order of the work. An unknown key is an error.
`gowall config check` checks the file and prints the config that gowall uses.

## Sections

| Key | Default | Sets |
|---|---|---|
| `extends` | none | A base config: a file, or a [pinned GitHub link](plugins.md#add-a-base-config) |
| `process.algorithm` | `kmeans` | `kmeans`, `mediancut` or `octree` |
| `process.candidates` | `24` | Colours to take from the image |
| `process.seed` | `1` | Same seed and image give the same result |
| `process.max_iterations` | `32` | Iteration limit of k-means |
| `process.sample_size` | `512` | Scale the longest side down to this first; `0` keeps the size |
| `process.merge_distance` | `0.04` | Merge candidates closer than this (OKLab distance) |
| `pairing.strength` | `0.5` | 0 keeps the image hue, 1 takes the reference hue |
| `pairing.tone_pull` | `0.5` | How far lightness and chroma follow the reference |
| `blanket.lightness`, `.chroma`, `.hue` | `0` | Change all matched colours |
| `brights.lightness`, `.chroma`, `.hue` | `0.10`, `0`, `0` | Make a bright slot from its normal slot |
| `context.foreground_contrast` | `4.5` | Minimum contrast of the foreground |
| `context.ansi_contrast` | `3.0` | Minimum contrast of a slot; `0` is off |
| `context.min_distinct` | `0.05` | Warn when two hue slots are closer |
| `appearance.mode` | `auto` | `auto`, `dark` or `light` |

Lightness is added. Chroma is relative: `-0.2` is 20% less. Hue is in degrees.

`auto` asks the desktop for its colour scheme through the XDG portal. With no answer in one
second, it uses `dark`. `--mode dark` or `--mode light` on `apply` and `template render` wins over
the config.

[Templates](templates.md) and [plugins](plugins.md) have their own sections:
`[templates]` and `[plugins.<name>]`.

## Slots

The slots are `black`, `red`, `green`, `yellow`, `blue`, `magenta`, `cyan`, `white`, their
`bright_` forms, `background` and `foreground`. The eight normal slots, `background` and
`foreground` need a `reference`.

```toml
[slots.red]
reference = "#c87b7b"
strength = 0.8   # own pairing.strength
adjust = { lightness = 0.02 }

[slots.black]
reference = "#282a2e"
lock_lightness = 0.285

[slots.bright_blue]
pin = "#8abeff"   # exactly this
```

`adjust` also takes `chroma` and `hue`. There are also `lock_chroma` and `lock_hue`.

A pinned colour is not changed, even when its contrast is too low; gowall warns then.

## Named extra colours

```toml
[colors.accent]
from = "blue"           # from a slot

[colors.orange]
reference = "#de935f"   # from the image
```

Give each extra colour `from` or `reference`, not both. `adjust` and `pin` work as for slots, and
`strength` with `reference`.

## Files

| Path | Holds |
|---|---|
| `$XDG_CONFIG_HOME/gowall` | `config.toml`, `gowall.lock`, `templates/` |
| `$XDG_CACHE_HOME/gowall` | Downloaded plugins |
| `$XDG_STATE_HOME/gowall` | Backups and journals of each apply, and the last image |

gowall itself uses `$HOME/.config`, `$HOME/.cache` and `$HOME/.local/state` when these are unset.
Template targets do not: see [quick start](quick-start.md#set-xdg_config_home).
