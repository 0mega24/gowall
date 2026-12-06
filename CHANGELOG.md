# Changelog

All notable changes are listed here. The format follows Keep a Changelog, and versions follow
semantic versioning.

## [Unreleased]

### Added
- Pure theme generation with recipe validation, nine-stage traces, dark and light variants,
  contrast diagnostics, and minimum-cost candidate assignment.
- Pull-stage hue guards keep ANSI hue slots and chromatic extras inside their reference sectors,
  with a `hue-guard` warning when clamped. One recipe preserves slot character across forest, lake,
  and dusk fixtures in both modes. Later tuning stages remain unguarded.

### Changed
- v3 starts over: a new module (`github.com/0mega24/gowall/v3`) with only `gowall version`.
  The v1 code stays on main.
