{
  description = "web-security: boot.dev course";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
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
        pkgs = import nixpkgs { inherit system; };

        # Temporary: nixpkgs#599489 (go 1.27.5) is still on staging.
        # Remove this override once nixos-unstable has it, and switch
        # back to plain `go` in the package list below.
        go = pkgs.go_1_27.overrideAttrs (old: rec {
          version = "1.27.5";
          src = pkgs.fetchurl {
            url = "https://go.dev/dl/go${version}.src.tar.gz";
            # Replace with the real hash from the first `nix develop` error,
            # or from: nix store prefetch-file https://go.dev/dl/go1.27.5.src.tar.gz
            hash = "sha256-cri6xmlmaxpycG8HA7q/iTbzFhg6/UzcR5rbKlmzR3k=";
          };
        });
      in
      {
        # `nix develop` - reproducible dev environment.
        devShells.default = pkgs.mkShell {
          packages = [
            # Go toolchain (overridden above)
            go
          ]
          ++ (with pkgs; [
            gopls
            gotools
            golangci-lint
            govulncheck
            wgo # file-watch live reload for `make watch`

            # Database tools
            # goose
            # sqlc
            # postgresql_18
          ]);

          shellHook = ''
            # export JWT_SECRET="dev-only-change-me"
            # export GOFLAGS="-mod=readonly"
            # The overridden go_1_27 is the only toolchain; fail loudly rather
            # than silently downloading one if go.mod ever outruns nixpkgs.
            export GOTOOLCHAIN="local"
            echo "web-security dev shell"
            echo "  go:        $(go version | cut -d' ' -f3)"
          '';
        };

      }
    );
}
