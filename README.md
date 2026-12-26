# gowall

One wallpaper in, a whole desktop of colours out. gowall is for people on Linux who want their
terminals and desktop apps in the colours of the wallpaper, with text they can still read.

It turns an image into 16 ANSI colours, a background, a foreground and named extras through a
config you build once. Templates write them into your apps. A colour of a given character always
lands in the same slot.

![gowall apply -n previews the files for lake.png, then gowall apply writes the alacritty and kitty colour files and prints the include lines to add](docs/demo/apply.gif)

Documentation: [docs.omega24.dev/gowall](https://docs.omega24.dev/gowall/)

## Install

```sh
nix run github:0mega24/gowall -- version   # try it
nix profile install github:0mega24/gowall  # install it
```

The [releases page](https://github.com/0mega24/gowall/releases) has .deb, .rpm and pacman packages
and tarballs for amd64 and arm64. With Go 1.27:

```sh
go install github.com/0mega24/gowall/v3/cmd/gowall@latest
```

The `gowall` package on the AUR is a different program. See
[install](https://docs.omega24.dev/gowall/install/) for each way, the Home Manager and NixOS
modules, and the examples that `go install` does not bring.

## First use

The example templates write below `$XDG_CONFIG_HOME`, so set it if your system does not:

```sh
export XDG_CONFIG_HOME="$HOME/.config"
gowall init --templates alacritty,kitty   # copy a config and two templates
gowall apply -n lake.png                  # show the files it would write
gowall apply lake.png                     # write them; prints the lines to add to each app
gowall restore                            # undo the last apply
```

## Status and limits

- Linux only.
- gowall writes files. It does not set the wallpaper or reload your apps.
- Configs and templates of gowall 2 do not load: start again with `gowall init`.

## Docs

- [Install](https://docs.omega24.dev/gowall/install/)
- [Quick start](https://docs.omega24.dev/gowall/quick-start/)
- [Why gowall](https://docs.omega24.dev/gowall/why/)
- [The workshop](https://docs.omega24.dev/gowall/workshop/): tune colours on the wallpaper
- [Templates](https://docs.omega24.dev/gowall/templates/)
- [Plugins](https://docs.omega24.dev/gowall/plugins/)
- [Config](https://docs.omega24.dev/gowall/config/)
- [Commands](https://docs.omega24.dev/gowall/commands/)

## Build from source

```sh
git clone https://github.com/0mega24/gowall && cd gowall
make build && ./bin/gowall version   # enters the Nix dev shell when needed
make check                           # the merge gate
```

See [CONTRIBUTING.md](CONTRIBUTING.md) and [CHANGELOG.md](CHANGELOG.md).

## License

Apache License 2.0. See [LICENSE](LICENSE).

**AI use.** gowall 3 is written with the help of Claude, an AI coding assistant made by Anthropic.
The author directs the work, reviews each change for function and intent, and decides what goes
in.
