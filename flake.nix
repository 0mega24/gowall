{
  description = "gowall: one wallpaper in, a whole desktop of colours out";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    # shortcut: Go 1.27.5 (stdlib security fixes) is in nixos-26.05 but not yet in unstable; drop
    # this input and goOverlay once unstable has it.
    nixpkgs-go.url = "github:NixOS/nixpkgs/nixos-26.05";
  };

  outputs =
    {
      self,
      nixpkgs,
      nixpkgs-go,
    }:
    let
      inherit (nixpkgs) lib;
      # Linux only: the appearance portal and the themed apps are Linux desktop programs.
      systems = [
        "x86_64-linux"
        "aarch64-linux"
      ];
      goOverlay =
        _final: prev:
        let
          inherit (nixpkgs-go.legacyPackages.${prev.stdenv.hostPlatform.system}) go_1_27;
        in
        {
          go_latest = go_1_27;
          buildGoLatestModule = prev.buildGoLatestModule.override { go = go_1_27; };
        };
      forAllSystems =
        f: lib.genAttrs systems (system: f (nixpkgs.legacyPackages.${system}.extend goOverlay));

      # One version source: internal/version/VERSION (also embedded in the Go binary).
      baseVersion = lib.fileContents ./internal/version/VERSION;
      version = "${baseVersion}+${self.shortRev or self.dirtyShortRev or "dirty"}";
      rev = self.rev or self.dirtyRev or "dirty";

      mkGowall = pkgs: pkgs.callPackage ./nix/package.nix { inherit version rev; };
    in
    {
      packages = forAllSystems (pkgs: {
        gowall = mkGowall pkgs;
        default = self.packages.${pkgs.stdenv.hostPlatform.system}.gowall;
      });

      overlays.default = final: _prev: { gowall = mkGowall final; };

      devShells = forAllSystems (pkgs: import ./nix/devshells.nix { inherit pkgs; });

      nixosModules.default = import ./nix/nixos-module.nix self;
      homeManagerModules.default = import ./nix/hm-module.nix self;

      checks = forAllSystems (pkgs: {
        # Builds gowall and runs the Go tests in checkPhase.
        package = self.packages.${pkgs.stdenv.hostPlatform.system}.default;
        nixfmt = pkgs.runCommand "nixfmt-check" { nativeBuildInputs = [ pkgs.nixfmt ]; } ''
          nixfmt --check ${./flake.nix} ${./nix}/*.nix
          touch $out
        '';
      });

      formatter = forAllSystems (pkgs: pkgs.nixfmt);
    };
}
