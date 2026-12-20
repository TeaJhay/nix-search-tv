let
  nixpkgs = builtins.getFlake "github:NixOS/nixpkgs/nixos-unstable";
  hjem    = builtins.getFlake "github:feel-co/hjem";
  rum     = builtins.getFlake "github:snugnug/hjem-rum";
  pkgs    = nixpkgs.legacyPackages.x86_64-linux;

  eval = nixpkgs.lib.nixosSystem {
    system = "x86_64-linux";
    modules = [
      hjem.nixosModules.default
      { hjem.extraModules = [ rum.hjemModules.default ]; }
    ];
  };

  options = (eval.options.hjem.users.type.getSubOptions [ ]).rum;
in
(pkgs.nixosOptionsDoc {
  inherit options;
  warningsAreErrors = false;
}).optionsJSON
