# Quick start

Get colour files for your apps from one wallpaper, and undo it if you do not like them. The
example here themes Alacritty and kitty. [Templates](templates.md) lists the other apps.

## Set XDG_CONFIG_HOME

The example templates write below `$XDG_CONFIG_HOME`. Many systems leave it unset, and gowall
then puts the files at the root of the disk, where it cannot write them. Set it in your shell
profile:

```sh
export XDG_CONFIG_HOME="$HOME/.config"
```

## Make your config

```sh
gowall init --templates alacritty,kitty
```

This copies the `ansi16` config and two templates to `$XDG_CONFIG_HOME/gowall`
(`gowall config path` prints the config file). They are your files now. `init` does not overwrite:
it stops if a file is there already.

![gowall init copies the config and templates, then gowall init --list compares the examples with your copies](demo/init.gif)

## Apply a wallpaper

```sh
gowall apply -n lake.png   # dry run
gowall apply lake.png      # write
```

`apply` reads JPEG, PNG, GIF, WebP, BMP and TIFF. It prints each file and, for a new file, the
line to add to the app config:

```text
add to alacritty.toml: [general] import = ["gowall.toml"]
add to kitty.conf: include gowall.conf
```

Add those lines once. gowall does not reload your apps.

## Undo it

```sh
gowall restore
```

Each apply keeps backups and a journal. `restore` puts back the files of the last apply, and
removes the files that the apply made. Run it again to go back one more apply. It stops without a
change if a file changed after the apply.

![gowall restore puts back the files of the last apply](demo/restore.gif)

## See the colours first

`gowall generate lake.png` prints the colours for the dark and the light variant, and writes
nothing. It also prints warnings, for example when the image has no colour near a slot. Add `-v`
for every note and `--json` for scripts.

![gowall generate prints the colours for an image with their diagnostics](demo/generate.gif)

## Set it with your wallpaper

```sh title="set-wallpaper"
#!/bin/sh
# set-wallpaper <image>: set the wallpaper and theme the desktop.
swaybg -m fill -i "$1" &
gowall apply "$1" || echo "gowall apply failed ($?)" >&2
```

Without `-v`, `apply` prints the number of warnings as one line on stderr.
