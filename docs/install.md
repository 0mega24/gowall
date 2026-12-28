# Install

gowall runs on Linux, on amd64 and arm64. Pick one of the ways below, then go to the
[quick start](quick-start.md).

## Nix

```sh
nix run github:0mega24/gowall -- version   # try it
nix profile install github:0mega24/gowall  # install it
```

This builds the newest commit of `main`.

<details>
<summary>Home Manager module</summary>

```nix
# flake.nix
inputs.gowall = {
  url = "github:0mega24/gowall";
  inputs.nixpkgs.follows = "nixpkgs";
};

# a Home Manager module with access to inputs
imports = [ inputs.gowall.homeManagerModules.default ];
programs.gowall.enable = true;
```

See the [module options](../nix/hm-module.nix).

</details>

<details>
<summary>NixOS module</summary>

With the same flake input:

```nix
imports = [ inputs.gowall.nixosModules.default ];
programs.gowall.enable = true;
```

See the [module options](../nix/nixos-module.nix).

</details>

## Packages

The [releases page](https://github.com/0mega24/gowall/releases) has .deb, .rpm and pacman packages
and tarballs. Download your file and `checksums.txt`, then check the file before you install it:

```sh
sha256sum --check --ignore-missing checksums.txt
sudo apt install ./gowall_*_amd64.deb              # Debian, Ubuntu
sudo dnf install ./gowall-*.x86_64.rpm             # Fedora, RHEL
sudo pacman -U ./gowall-*-x86_64.pkg.tar.zst       # Arch, Artix
```

The packages add shell completions and put the example configs and templates in
`/usr/share/gowall/examples`. A tarball has them in its `examples` folder: copy that folder to
`$HOME/.local/share/gowall/examples`.

## Arch, from source

The repo has a [PKGBUILD](../packaging/aur/PKGBUILD) that builds a release from source. Put it in
an empty folder and run `makepkg -si`.

> [!WARNING]
> The `gowall` package on the AUR is a different program by another author. Do not use it to
> install this one.

## Go

```sh
go install github.com/0mega24/gowall/v3/cmd/gowall@latest   # needs Go 1.27
```

`go install` gives no examples, and `gowall init` needs them. Copy the `examples` folder of the
repo to `$HOME/.local/share/gowall/examples`.

## From source

```sh
git clone https://github.com/0mega24/gowall && cd gowall
make build && ./bin/gowall version   # enters the Nix dev shell when needed
make install                         # to $HOME/.local (PREFIX=... to change), with the examples
```

`nix build` makes the Nix package in `result/bin/gowall`. Without Nix, `make build DEV=` uses the
Go on your PATH.
