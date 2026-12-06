# Known issues

- The layout test lists files through git. `go test` caches a result by what the test itself
  opens, so touchDirs in internal/layout_test.go reads the checked directories.
