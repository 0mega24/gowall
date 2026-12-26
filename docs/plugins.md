# Plugins

Use a template or a base config from a GitHub repo, pinned so that it cannot change under you.
A template writes files in your home: read it before you add it.

## Add a template

```sh
gowall plugin add https://github.com/0mega24/gowall/blob/main/examples/templates/waybar.tmpl \
  --name waybar --target '$HOME/.config/waybar/gowall.css'
```

This downloads the file and adds it to your config, turned on:

```toml
[plugins.waybar]
source = "https://github.com/0mega24/gowall/blob/main/examples/templates/waybar.tmpl"
target = "$HOME/.config/waybar/gowall.css"
enabled = true
```

A template plugin needs `--target`: `apply` does not use the target in its header. You need a
config first, from [`gowall init`](quick-start.md#make-your-config).

![gowall plugin add pins the waybar template, then gowall plugin list shows it cached](demo/plugin.gif)

## Add a base config

For a `.toml` link, `plugin add` downloads the file and prints the `extends` line. Put it at the
top of your config yourself. Your own values win over the base, so remove from your config what
the base should set. A linked config cannot set templates, plugins or a local `extends`.

## The lock

`gowall.lock`, beside the config, pins each plugin to a commit and a SHA-256. `apply` reads only
the checked cache and never downloads. Only `plugin add`, `update` and `fetch` use the network.

| Command | Does |
|---|---|
| `gowall plugin list` | Show each plugin, its commit and the state of the cache |
| `gowall plugin update [name]` | Show the diff to the newest version |
| `gowall plugin update --yes` | Accept it and move the lock |
| `gowall plugin fetch` | Fill the cache again from the lock, on a new machine |
| `gowall plugin remove <name>` | Remove it from the config and the lock; the cache stays |

A link must have the form `https://github.com/owner/repo/blob/ref/path`. Folder links do not work,
and a file can be 1 MiB at most.
