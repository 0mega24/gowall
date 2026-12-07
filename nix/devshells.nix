{ pkgs }:
{
  default = pkgs.mkShell {
    packages = with pkgs; [
      go_latest
      gopls
      gotools
      delve
      golangci-lint
      gofumpt
      goreleaser
      gnumake
      git
      nixfmt
      statix
      deadnix
      nil
      taplo
      jq
      typos
      actionlint
      zizmor
    ];
    shellHook = ''
      # Use the Go from Nix; never download another toolchain.
      export GOTOOLCHAIN=local
    '';
  };
}
