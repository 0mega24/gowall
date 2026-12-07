# Known issues

- The layout test lists files through git. `go test` caches a result by what the test itself
  opens, so touchDirs in internal/layout_test.go reads the checked directories.

- Apply journals and backups are kept under the state folder. Automatic pruning is not yet supported.

- A stdout write error after a successful apply returns exit code 1, although the files were applied.
