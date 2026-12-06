{
  description = "gowall: one wallpaper in, a whole desktop of colours out";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
  };

  outputs =
    { self, nixpkgs }:
    let
      inherit (nixpkgs) lib;
      # Linux only: the appearance portal and the themed apps are Linux desktop programs.
      systems = [
        "x86_64-linux"
        "aarch64-linux"
      ];
      forAllSystems = f: lib.genAttrs systems (system: f nixpkgs.legacyPackages.${system});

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
