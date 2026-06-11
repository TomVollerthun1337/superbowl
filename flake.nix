{
  description = "superbowl-service — post a random superb owl image from the fediverse to MS Teams";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-25.05";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs = { self, nixpkgs, flake-utils }:
    flake-utils.lib.eachDefaultSystem (system:
      let
        pkgs = nixpkgs.legacyPackages.${system};

        superbowl-service = pkgs.buildGoModule {
          pname = "superbowl-service";
          version = "0.1.0";
          src = ./.;
          vendorHash = null; # No third-party dependencies (standard library only).
          subPackages = [ "cmd/superbowl" ];

          postInstall = ''
            mv $out/bin/superbowl $out/bin/superbowl-service
          '';
        };
      in
      {
        packages = {
          default = superbowl-service;
          superbowl-service = superbowl-service;
        };

        apps.default = {
          type = "app";
          program = "${superbowl-service}/bin/superbowl-service";
        };

        devShells.default = pkgs.mkShell {
          packages = with pkgs; [
            go_1_23
            gopls
            gotools        # goimports, godoc, etc.
            golangci-lint
            delve          # debugger
          ];

          shellHook = ''
            echo "superbowl-service Go dev environment"
            echo "Go $(go version | awk '{print $3}')"
            echo "  run:   go run ./cmd/superbowl"
            echo "  test:  go test ./..."
          '';
        };
      });
}
