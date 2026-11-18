# The flake's checks, named as policy/project/policy.cue requires them.
{ pkgs }:
let
  inherit (pkgs) lib reel-life;

  # A Go check runs one Makefile target in the package's own build
  # environment: its source, vendored modules and Go toolchain, offline. The
  # Makefile stays the one definition of what each target runs.
  makeTarget = name: target: reel-life.overrideAttrs {
    pname = "reel-life-${name}";
    # The package's vendored modules as built, rather than a second
    # fixed-output fetch under this check's name.
    inherit (reel-life) goModules;
    buildPhase = ''
      runHook preBuild
      # Tests may read their source paths, so they build without -trimpath,
      # as buildGoModule builds a package's own tests.
      export GOFLAGS=''${GOFLAGS//-trimpath/}
      make ${target}
      runHook postBuild
    '';
    doCheck = false;
    installPhase = ''
      touch $out
    '';
  };
in
{
  build = reel-life;
  go-test = makeTarget "go-test" "test";
  go-vet = makeTarget "go-vet" "vet";
  eval = makeTarget "eval" "eval";
}
// lib.optionalAttrs pkgs.stdenv.isLinux {
  outcome-report = import ./tests/outcome-report.nix { inherit pkgs; };
}
