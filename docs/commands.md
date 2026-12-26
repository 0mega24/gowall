# Commands

Every command of gowall, its flags and its exit codes. `gowall <command> --help` prints the same
flags.

| Command | Does |
|---|---|
| `gowall init` | Copy an example config and templates. `--config <name>` (default `ansi16`, or `xterm`), `--templates a,b`, `--list` |
| `gowall generate <image>` | Print the dark and light colours. `-v` every diagnostic, `--json` the full theme |
| `gowall apply <image>` | Write the enabled templates. `-n`, `--dry-run`; `-v`, `--verbose`; `--mode dark\|light` |
| `gowall restore` | Undo the last apply |
| `gowall tui [image]` | The [workshop](workshop.md) |
| `gowall template list` | Templates, their targets and if they are on |
| `gowall template render <name> <image>` | Print one template. `--mode dark\|light` |
| `gowall config path`, `config check` | Print the config path; check the config and print it |
| `gowall plugin add <link>` | Pin a file from GitHub. `--name`, `--target` |
| `gowall plugin list`, `update`, `fetch`, `remove` | See [plugins](plugins.md); `update` takes `--yes` |
| `gowall completion <shell>` | Shell completion |
| `gowall version` | Print the version |

`init --list` shows the examples and marks your copies as `same` or `changed`.

## Exit codes

| Code | Means |
|---|---|
| 0 | Done |
| 1 | Error |
| 2 | Usage error |
| 3 | Restore conflict: a file changed after the apply; nothing was restored |
| 4 | Partial apply: some files were written before the error; `gowall restore` undoes them |

## Diagnostics

| Code | Means |
|---|---|
| `far-match` | The image has no colour near the reference |
| `reused-candidate` | Too few different colours in the image; one serves two slots |
| `indistinct` | Two hue slots are closer than `context.min_distinct` |
| `contrast-unmet` | No lightness gives the minimum contrast |
| `pin-contrast` | A pinned colour is below the minimum contrast |
| `displaced` (info) | A slot's nearest colour went to another slot |
| `hue-guard` (info) | A hue was kept inside the range of its slot |
| `contrast-adjusted` (info) | Lightness moved to meet contrast |
