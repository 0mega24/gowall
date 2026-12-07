# Known issues

- The layout test lists files through git. `go test` caches a result by what the test itself
  opens, so touchDirs in internal/layout_test.go reads the checked directories.

- Apply journals and backups are kept under the state folder. Automatic pruning is not yet supported.

- A stdout write error after a successful apply returns exit code 1, although the files were applied.

- GitHub folder links (plugin packs) are not supported yet. Add each file with a blob link.

- `plugin add` and `plugin remove` rewrite the root config, so its comments are lost. The
  previous file stays in `config.toml.bak`.
