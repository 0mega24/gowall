# gowall

One wallpaper in, a whole desktop of colours out.

gowall turns an image into 16 ANSI colours, background, foreground and named extras through a
config you build once. A colour of a given character always lands in the same slot, so every
wallpaper gives a theme with the same contrast and meaning. Templates then write themes for your
apps, and `gowall restore` undoes any apply.

> [!NOTE]
> **v3 is being rewritten from scratch on this branch.** `gowall init`, `gowall config` and `gowall version` are available. The
> design is in [docs/DESIGN.md](docs/DESIGN.md). The v1 code is on `main`.

![A terminal runs gowall version, which prints 3.0.0-dev, then gowall --help, which lists the commands](docs/demo/version.gif)
## Getting started

With the packaged examples installed:

```sh
gowall init                 # copy the ansi16 config
gowall init --list          # compare available examples with your copies
gowall config check         # validate and print the effective config
```

Use `gowall init --config xterm` for classic references. `gowall config path` prints the file path.

## Build

```sh
make build          # with Nix: ./bin/gowall
make check          # the merge gate
make help           # every target
```

Without Nix: Go 1.27 or newer, `go build -o gowall ./cmd/gowall`.

## License

Apache License 2.0. See [LICENSE](LICENSE).
