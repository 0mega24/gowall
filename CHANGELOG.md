# Changelog

All notable changes are listed here. The format follows Keep a Changelog, and versions follow
semantic versioning.

## [Unreleased]

### Changed
- The long reference moved from the README to the pages in `docs/`, with new sections on config keys,
  files and diagnostics.

## [3.1.0] - 2026-12-21

### Added
- Wallpapers in WebP (lossy and lossless), BMP and TIFF. The format comes from the file
  contents, so a WebP file with a .jpg name works too. An unknown format now says which
  formats gowall reads.

### Security
- Built with Go 1.27.5, which fixes standard library flaws in net/http and encoding/json.

## [3.0.0] - 2026-12-06

### Fixed
- Light variant: white and bright_white now meet `ansi_contrast` too, so CLIs that draw
  secondary text in white stay readable on a light background. Dark black stays exempt.
- `gowall init` writes `# from example <name>` as the first line of config.toml. `init --list`
  compares only that example, without the `[templates] enabled` line; other configs show plain.
- TUI apply dialog: the border keeps the frame background, so no shade shows outside the box.
- TUI status line: "1 warning", not "1 warnings".
- rofi example: colour names use `bright-black` and so on, because rasi names allow no `_`;
  rofi 2.1 rejected the old file.
- TUI save (`ctrl+s`) writes only the values that differ from the `extends` chain, so later
  base changes still flow through.
- The apply dialog's top-right corner is closed.
- TUI: backgrounds stay filled after coloured text (help popup, Preview panes), the light
  "black bg" sample is readable, and the status line counts only warnings.
- Keep example neutral slots dark or light with reference lightness locks.
- Follow the desktop colour scheme in auto mode, with a one-second portal deadline and dark fallback.
- Enable the templates selected by `gowall init --templates` in the copied config.
- Preserve target symlinks and special permission bits during apply and restore.
- Reject template targets that resolve to the same file.
- Resume interrupted restores and ignore journal folders without a journal file.
- Sync journal parent folders before target changes and target folders after removal.

### Added
- AUR package: `packaging/aur/PKGBUILD` builds gowall from the tag tarball with completions and
  examples.
- The workshop edits: Config values step with ← → or take a typed value; the Adjust tab tunes
  each slot (lightness, chroma, hue, strength, pin, reference) with its per-stage trace; the
  Templates tab toggles templates and shows the rendered file, its source, or a diff against the
  file on disk. `ctrl+s` saves the config, `A` reviews and applies, `o` opens another image, and
  `q` asks once when changes are unsaved. Engine API: `ApplyResult`, `TemplatesOf`, `ConfigPath`;
  theme API: `Color.OKLCH`.
- Pinned GitHub template and config plugins, a verified offline cache, and
  `plugin add|list|update|fetch|remove`. Updates show a diff and require `--yes` to move the lock.
  A linked config cannot set templates, plugins or local extends.
- `gowall tui [image]` opens the fixed workshop frame with read-only Config, Palette and Preview
  tabs, per-tab help, dark/light switching, and a small-terminal screen. Successful applies save
  the last image for the next workshop session.
- Image generation and local template list/render commands, dry-run apply, journaled writes with
  backups, and restore with conflict checks. Added init, generate, apply, and restore demo tapes.
- Desktop colour-scheme reader through the XDG portal, with support for older portals and errors
  that let callers fall back when the session bus or portal is unavailable.
- Strict TOML config loading, defaults, file inheritance, atomic saves with backups, and capture.
  Shipped ansi16 and xterm examples, `gowall init`, and `gowall config path|check`.
- Strict template headers and theme rendering, with example themes for Alacritty, kitty, Ghostty,
  foot, rofi, Waybar, GTK 3/4, and POSIX shells.
- Pure theme generation with recipe validation, nine-stage traces, dark and light variants,
  contrast diagnostics, and minimum-cost candidate assignment.
- Pull-stage hue guards keep ANSI hue slots and chromatic extras inside their reference sectors,
  with a `hue-guard` warning when clamped. One recipe preserves slot character across forest, lake,
  and dusk fixtures in both modes. Later tuning stages remain unguarded.
- Contrast fitting moves lightness away from the background and tries the other way when that
  cannot meet the target; a normal and its bright share one shift size.

### Changed
- Without `-v`, `gowall apply` prints its warnings as one line on stderr: `N warnings; gowall
  generate <image> -v lists them`. `generate` still lists each warning.
- The README describes v3: install, quick start, the workshop, config, templates, plugins, a
  wallpaper script, commands and exit codes. The plugin demo adds waybar and lists it.
- Report hue guards as info. Generate and apply show info diagnostics only with `-v` or `--verbose`,
  and print each diagnostic with its actual severity.
- v3 starts over: a new module (`github.com/0mega24/gowall/v3`) written from scratch. Configs
  and templates from earlier versions do not load; start again with `gowall init`.
