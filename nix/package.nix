{
  lib,
  stdenv,
  buildGoLatestModule,
  git,
  installShellFiles,
  version,
  rev ? "unknown",
}:

buildGoLatestModule (finalAttrs: {
  pname = "gowall";
  inherit version;

  # Only the files the build needs, so a docs change does not rebuild gowall.
  src = lib.fileset.toSource {
    root = ../.;
    fileset = lib.fileset.unions [
      ../go.mod
      ../go.sum
      ../cmd
      ../internal
      ../examples
      (lib.fileset.maybeMissing ../theme)
      (lib.fileset.maybeMissing ../config)
      (lib.fileset.maybeMissing ../engine)
    ];
  };

  # Run `make nix-vendor-hash` after a go.mod change.
  vendorHash = "sha256-7K17JaXFsjf163g5PXCb5ng2gYdotnZ2IDKk8KFjNj0=";

  env.CGO_ENABLED = 0;

  ldflags = [
    "-s"
    "-w"
    "-X github.com/0mega24/gowall/v3/internal/version.Version=${finalAttrs.version}"
    "-X github.com/0mega24/gowall/v3/internal/version.Commit=${rev}"
  ];

  nativeBuildInputs = [ installShellFiles ];

  # The layout test needs git; it skips in a tree that is not a checkout, as here.
  nativeCheckInputs = [ git ];
  preCheck = ''
    export HOME="$TMPDIR"
  '';

  postInstall =
    lib.optionalString (stdenv.buildPlatform.canExecute stdenv.hostPlatform) ''
      installShellCompletion --cmd gowall \
        --bash <($out/bin/gowall completion bash) \
        --zsh <($out/bin/gowall completion zsh) \
        --fish <($out/bin/gowall completion fish)
    ''
    + ''
      # Examples are plain files for `gowall init` to copy; nothing is built into the binary.
      mkdir -p $out/share/gowall/examples
      cp -R examples/. $out/share/gowall/examples/
    '';

  meta = {
    description = "One wallpaper in, a whole desktop of colours out";
    homepage = "https://github.com/0mega24/gowall";
    license = lib.licenses.asl20;
    mainProgram = "gowall";
    platforms = lib.platforms.linux;
  };
})
