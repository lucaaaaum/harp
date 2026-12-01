{
  description = "harp, the csharp improver";

  inputs = {
    nixpkgs.url = "github:nixos/nixpkgs?ref=nixpkgs-unstable";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs =
    {
      self,
      nixpkgs,
      flake-utils,
    }:
    flake-utils.lib.eachDefaultSystem (
      system:
      let
        pkgs = import nixpkgs {
          inherit system;
        };
        shellPackages = with pkgs; [
          go_1_27
          gopls
          gotools
          go-tools
          dotnet-sdk
        ];
      in
      {
        packages.api = pkgs.callPackage ./nix/packages/api/default.nix { src = self; };
        devShells.default = pkgs.mkShell {
          buildInputs = shellPackages;
        };
      }
    )
    // {
      nixosModules.api = import ./nix/modules/api.nix self;
    };
}
