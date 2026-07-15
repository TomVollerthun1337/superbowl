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
      in
      {
        devShells.default = pkgs.mkShell {
          packages = with pkgs; [
            go_1_23
            gopls
            gotools        # goimports, godoc, etc.
            golangci-lint
            delve          # debugger
            go-task        # task runner (Taskfile.yml)
          ];

          shellHook = ''
            echo "superbowl-service Go dev environment"
            echo "Go $(go version | awk '{print $3}')"
            echo "  run:   task run"
            echo "  build: task build"
            echo "  test:  task test"
            echo "  lint:  task lint"
            echo "  check: task check"
            echo "  (task --list for all)"
          '';
        };
      });
}
