# Demo recordings

The gifs in the README and in the docs pages are recorded with [vhs](https://github.com/charmbracelet/vhs) from the
`*.tape` files in this folder.

## Record

```sh
make demo
```

`make demo` builds `bin/gowall`, gets vhs and JetBrains Mono from nixpkgs, and renders each
`docs/demo/*.tape` (not `theme.tape`) to the gif named in its `Output` line. Commit the gifs.

- `theme.tape`: the shared look (font, size, colours, window 1200×640). Each tape sources it.
- `fonts.conf`: fontconfig sees only the nixpkgs font, so a recording looks the same on every
  machine.
- `setup.sh`: each tape sources it while hidden. It sets a scratch `HOME=/tmp/gowall-demo` with
  the XDG folders under it, so a recording never reads or writes your real config, and it copies
  the sample wallpapers to `~/Pictures/`.
- `make demo` runs without low priority (`LOWPRIO=0`): vhs drops frames at low priority.

New tape: copy `version.tape`, change the `Output` line and the steps after `Show`.

## Sample wallpapers

`wallpapers/{forest,lake,dusk}.png`, 960×540, made once with
[wallforge](https://github.com/0mega24/wallforge): three clearly different colour worlds. forest
uses our own list of greens and browns with one ochre accent; lake and dusk use the glacier and
sunset palettes of wallforge (`palettes/*.txt` in that repo). To make them again, from the repo
root:

```sh
wf() { nix run github:0mega24/wallforge/0f97b7ec288c68b773a2f9b59735b4d8823d0af4 -- "$@"; }
wf 16241a 1f3a24 2d5a2e 4a7a3a 6f9a4c 4a3320 6e4e2e b8862e -t lowpoly -s 960x540 --seed 3 -o docs/demo/wallpapers/forest.png
wf 0b1d2a 12384f 1f6f8b 5fb3c4 c9eef0 -t waves -s 960x540 --seed 1 -o docs/demo/wallpapers/lake.png
wf 261024 44152a 6a212e 9c3934 df6d35 f58b34 ffd7a6 -t scene -s 960x540 --seed 2 -o docs/demo/wallpapers/dusk.png
```

## Tapes

The steps of the TUI tapes come from the mockup walkthrough (TUI mockups, linked from
docs/progress.md).

| Tape | Milestone | Shows |
|---|---|---|
| `version` | now | `gowall version`, `gowall --help` |
| `init` | M3 | `gowall init` |
| `generate` | M4b | `gowall generate` |
| `apply` | M4b | `gowall apply lake.png` |
| `restore` | M4b | `gowall restore` |
| `plugin` | M6 | `gowall plugin add` (waybar), `gowall plugin list` |
| `tui` | M7 | tour, the full walkthrough: open forest.png; Config `↓ ↓ ↓ ↓ ←`; `2` Adjust, `↓` to red, `S S`, `L L`; `3` Palette; `5` Preview, `m`; `4` Templates, `v v` diff; `ctrl+s`; `A`, `y`; then in a shell `gowall apply lake.png`, then `gowall restore` |
| `tui-tune` | M7 | Adjust: tune red: `2` Adjust, `↓` to red, `S S`, `L L` |
| `tui-help` | M7 | `?` help popup |
| `tui-apply` | M7 | `ctrl+s`, `A`, `y`; then in a shell `gowall apply lake.png`, then `gowall restore` |
