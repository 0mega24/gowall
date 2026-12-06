# 0001: demo recording pipeline (bd gowall-t5j.1)

## Goal
gowall gets tandem-style vhs recordings: a `make demo` target that renders every `docs/demo/*.tape`
to a `.gif`, a shared look, a private scratch HOME, and three sample wallpapers. Today only
`gowall version` exists, so the first tape records `gowall version` and `gowall --help`. Later
milestones add one tape per feature; this task builds the pipeline and the plan for those tapes.

## Files to read
- `AGENTS.md`, `docs/DESIGN.md` (TUI and Locked project structure), `Makefile`, `README.md`.
- tandem's pipeline, copied below in "Reference". Copy its shape, rename to gowall.

## Constraints
- New files only under `docs/demo/` (allowed by the locked tree: it is inside `docs/`), plus the
  `demo` target in the Makefile, `.gitignore` if needed, and the README embed.
- vhs comes from nixpkgs through `nix shell nixpkgs#vhs ...` in the target, as in tandem. No new
  flake input, no new dev-shell package.
- The recording must look the same on any machine: take the font from nixpkgs (JetBrains Mono),
  not from the system. Put its font folder into `docs/demo/fonts.conf` or FONTCONFIG_FILE through
  the Makefile.
- `LOWPRIO=0` while `demo` runs (tandem: vhs drops frames at low priority).
- Theme in `docs/demo/theme.tape`: background `#1d1f21`, foreground `#c5c8c6`, and the ANSI colours
  of the gowall TUI mockups: black `#282a2e`, red `#a54242`, green `#8c9440`, yellow `#de935f`,
  blue `#5f819d`, magenta `#85678f`, cyan `#5e8d87`, white `#707880`, bright black `#373b41`,
  bright red `#cc6666`, bright green `#b5bd68`, bright yellow `#f0c674`, bright blue `#81a2be`,
  bright magenta `#b294bb`, bright cyan `#8abeb7`, bright white `#c5c8c6`. Window 1200×640.
- `docs/demo/setup.sh`: scratch `HOME=/tmp/gowall-demo`, `XDG_CONFIG_HOME`, `XDG_CACHE_HOME`,
  `XDG_STATE_HOME` under it, so a recording never reads or writes real config. It copies the
  sample wallpapers to `~/Pictures/`.
- Sample wallpapers `docs/demo/wallpapers/{forest,lake,dusk}.png`, made once with wallforge
  (`nix run github:0mega24/wallforge -- ...`; run it with `--help` first) from its forest, glacier
  and sunset palettes. Three clearly different colour worlds. 960×540, each at most 300 KB.
  Write the exact commands in `docs/demo/README.md` so they can be made again.
- `docs/demo/README.md`: how to record, and a table of the planned tapes with the milestone that
  owns each: `version` (now), `generate` and `apply` and `restore` (M4b), `init` (M3), `plugin`
  (M6), `tui` tour, `tui-tune` (Adjust: tune red), `tui-help` (`?` popup), `tui-apply` (M7). Each
  planned row lists the keys and steps from the mockup walkthrough: open forest.png, Config ↓↓↓↓ ←,
  `2` Adjust ↓ to red, `S S`, `L L`, `3` Palette, `5` Preview, `m`, `4` Templates, `v v` diff,
  ctrl+s, `A`, `y`, then `gowall apply lake.png` in a shell, then `gowall restore`.
- README: one gif (`docs/demo/version.gif`) under the status note, with an alt text, as tandem does.
- Commit the rendered gif. Commits on branch `demo` only: `feat(demo): ...` / `docs(demo): ...`.
  Push `git push -u origin demo` at each green step.

## Done when
- `make demo` renders `docs/demo/version.gif` from a clean checkout, and the gif shows
  `gowall version` and `gowall --help` in the theme colours and JetBrains Mono.
- `make quick` passes (typos, format). `make check` passes.
- Final message: the commands you ran with their results, the gif size, the wallpaper sizes.
  bd: `bd update gowall-t5j.1 --append-notes "..."` if bd works in this checkout; skip it if not.

## Reference (tandem)
Makefile target:
```make
.PHONY: demo
demo: ## Record docs/demo/tandem.gif and the README feature gifs (vhs from nixpkgs)
	$(MAKE) build VERSION="$$(cat internal/version/VERSION)"
	PATH="$(CURDIR)/$(BIN_DIR):$$PATH" FONTCONFIG_FILE="$(CURDIR)/docs/demo/fonts.conf" \
	  nix shell nixpkgs#vhs nixpkgs#zsh -c sh -c 'for t in tandem status dryrun tui; do vhs docs/demo/$$t.tape || exit 1; done'
	rm -rf /tmp/tandem-demo
```
and `LOWPRIO ?= $(if $(filter demo,$(MAKECMDGOALS)),0,1)` in the preamble.

A tape:
```
Output docs/demo/tandem.gif
Source docs/demo/theme.tape
Set Width 1200
Set Height 640

Hide
Type "source docs/demo/setup.sh" Enter
Sleep 2s
Show

Sleep 1s
Type "tdm new my-feature api shared client" Sleep 500ms Enter
Sleep 5s
```
theme.tape sets Shell, FontFamily, FontSize 18, LineHeight 1.25, Padding 24, TypingSpeed 45ms, Theme.
