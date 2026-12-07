# 0012: example output quality and quieter diagnostics (bd gowall-t5j.11)

## Goal
The demo recordings showed weak output with `examples/configs/ansi16.toml` on forest.png: white
`#6d8363`, fg `#b3885c`, and a light variant with a mid-tan background that pushes colours to
`#ffffff`. Cause: the image sets the lightness of the neutral slots. Also `apply` prints 17
`warn` lines, most of them routine.

## Constraints
- Example configs (`ansi16.toml`, `xterm.toml`): set `lock_lightness` for `black`, `white`,
  `background` and `foreground` to the OKLab L of their reference (compute with golor, round to
  3 places), with a comment: neutral slots keep their role (dark or light); the image gives only
  the tint. Do not change other keys.
- `theme`: `hue-guard` diagnostics become severity `info` (an expected correction; `far-match`
  stays the warning).
- `internal/cli`: `generate` and `apply` print diagnostics by severity: `warn` always, `info`
  only with `-v`/`--verbose`. Print the real severity, not a fixed `warn`.
- No other behaviour changes.

## Tests (red first)
- config `TestExamples` (or a new test next to it): for each example config, generate on three
  generated striped images (a dark green forest, a blue lake, a dusk with orange and purple):
  dark bg L <= 0.30, dark fg L >= 0.80, dark white L >= 0.65, light bg L >= 0.85, light fg
  L <= 0.35, and no light ANSI slot 1-6 or 9-14 is `#ffffff`.
- cli: apply without `-v` prints no `info` line; with `-v` it does.

## Done when
`go test ./...` and `go vet ./...` pass. Do not commit. Final message: files, red and green
output, and the new `gowall generate` table for the forest test image.
