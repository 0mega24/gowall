self:
{
  config,
  lib,
  pkgs,
  ...
}:
let
  cfg = config.programs.gowall;
in
{
  options.programs.gowall = {
    enable = lib.mkEnableOption "gowall, desktop colours from a wallpaper";

    package = lib.mkOption {
      type = lib.types.package;
      default = self.packages.${pkgs.stdenv.hostPlatform.system}.default;
      defaultText = lib.literalExpression "gowall.packages.\${system}.default";
      description = "The gowall package.";
    };
  };

  config = lib.mkIf cfg.enable {
    environment.systemPackages = [ cfg.package ];
  };
}
