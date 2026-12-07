# 0013: plugins review fixes (bd gowall-t5j.8)

## Goal
Fix the review findings on the plugins commit (branch `plugins`, HEAD `feat(plugins)`), so a
linked config can never choose where gowall writes, every byte from the cache is checked, and
the plugin commands work with linked configs.

## Files to read
- `docs/briefs/0008-plugins.md`, `docs/DESIGN.md` ("Plugins", "Five rules").
- `config/config.go` (LoadWith, loadTables), `internal/plugins/{lock,client}.go`,
  `engine/engine.go` (Plan, Templates), `internal/cli/{plugins,config,engine}.go`.

## Rules to implement
1. (high) A linked (GitHub) config may not contain `[templates]` or `[plugins]` tables, nor
   `extends` other than another locked GitHub link. Error: "<link>: a linked config may not set
   templates, plugins or local extends". The user's own files (the root config and local
   extends files) keep all keys. Targets therefore always come from the user's files.
2. (high) Inside a linked config, an absolute or relative `extends` is an error (rule 1).
3. (medium) The resolver returns verified bytes, not a path:
   `LoadWith(path string, resolve func(link string) ([]byte, error))`. `loadTables` parses those
   bytes; nothing reads the cached file a second time.
4. (medium) Cache writes and reads go through `os.OpenRoot(<cache>/plugins)` (Go 1.24+), so a
   symlink inside the cache cannot point a write or read outside it.
5. (medium) `Client.HTTP.CheckRedirect`: allow a redirect only to the same scheme and host as the
   first request; at most 5 redirects.
6. (medium) `[plugins]` is allowed only in the root config file, not in any extended file (local
   or linked). Then `plugin remove` always edits the file that holds the entry.
7. (medium) `plugin add`, `plugin remove` and `plugin list` read the root config file without
   resolving `extends` (they only edit or show the root), so `plugin add <base link>` works when
   the config already extends that unlocked link.
8. (medium) `config check`, `template list`, `template render` and every engine path load the
   config with the plugin resolver (`LoadWith`), like `generate`.

## Constraints
- Copy the repo patterns. No new dependencies. Red-green TDD: one failing test per rule first,
  the review's concrete input where it has one (a remote `[plugins.a] target = "$HOME/.bashrc"`,
  an absolute extends to another cache file, a cache dir symlink to the config folder, a 302 to
  `http://127.0.0.1`, inherited plugin remove, bootstrap add, config check with a locked link).
- Write in docs/known-issues.md: `plugin add` and `plugin remove` save the config through
  `config.Save`, so comments in the user's config are lost (the `.bak` keeps them).
- Update docs/DESIGN.md "Plugins" with rules 1 and 6 in one or two lines.

## Done when
`make check` passes on dev-02 (you may run it). Then commit with
`git commit --fixup=<sha of feat(plugins)>` (one fixup commit) and `git push`. Final report:
red and green per rule, the `make check` tail, and the fixup sha.
