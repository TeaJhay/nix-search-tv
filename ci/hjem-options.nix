let
  nixpkgs = builtins.getFlake "github:NixOS/nixpkgs/nixos-unstable";
  hjem    = builtins.getFlake "github:feel-co/hjem";
  pkgs    = nixpkgs.legacyPackages.x86_64-linux;

  # nixosOptionsDoc evaluates the users submodule with this placeholder name
  placeholder = builtins.fromJSON ''"\u2039username\u203a"'';

  eval = nixpkgs.lib.nixosSystem {
    system = "x86_64-linux";
    modules = [
      hjem.nixosModules.default
      {
        users.users.${placeholder} = {
          isNormalUser = true;
          home = "/home/username";
        };
      }
    ];
  };
in
(pkgs.nixosOptionsDoc {
  options = eval.options.hjem;
  warningsAreErrors = false;
}).optionsJSON
