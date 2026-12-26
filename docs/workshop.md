# The workshop

Tune your config and see the result on a wallpaper at once, in the terminal.

```sh
gowall tui lake.png
```

Without an image, `tui` opens the image of the last apply. The terminal needs at least 80×24.
Each change makes the colours again. Press `?` to see the keys of the tab.

![The workshop steps merge_distance, tunes the red slot, shows the palette, the preview and a template diff, then saves and applies](demo/tui.gif)

## Tabs

| Tab | What you do there | Keys |
|---|---|---|
| 1 Config | Change a value; the side pane explains it | `←` `→` step, `enter` type |
| 2 Adjust | Tune one slot and see it after each stage | `l`/`L` lightness, `c`/`C` chroma, `h`/`H` hue, `s`/`S` pull strength, `r` use as reference, `p` pin, `x` reset |
| 3 Palette | See every output colour with its hex | `m` dark or light |
| 4 Templates | Turn templates on and off; see the result, the source or a diff against the file on disk | `space` on or off, `v` next view |
| 5 Preview | See a sample terminal session in both variants | |

## Save and apply

| Key | Does |
|---|---|
| `tab`, `shift+tab`, `1` to `5` | Change the tab |
| `↑` `↓` or `k` `j` | Move in the list |
| `o` | Open another image |
| `m` | Show the dark or the light variant |
| `ctrl+s` | Save the config; the old one stays as `config.toml.bak` |
| `A` | Show what apply would write; `y` applies, `n` cancels |
| `q` | Quit; press it twice if there are unsaved changes |

With `extends` in your config, `ctrl+s` writes only the values that differ from the base. Set
`NO_COLOR` for a view without colours.
