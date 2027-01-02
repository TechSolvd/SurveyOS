{
  description = "SurveyOS development environment";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
  };

  outputs =
    { nixpkgs, ... }:
    let
      system = "x86_64-linux";
      pkgs = import nixpkgs { inherit system; };
    in
    {
      devShells.${system}.default = pkgs.mkShell {
        packages = with pkgs; [
          # Backend
          go
          gopls
          golangci-lint
          delve
          gofumpt

          # Frontend
          nodejs_26
          pnpm

          # Database
          postgresql_19
          goose
          sqlc

          # API generation
          oapi-codegen

          # Browser testing
          playwright-driver.browsers

          # Build tools
          gcc
          gnumake
          pkg-config

          # Containers
          docker-client
          docker-compose

          # Utilities
          git
          gh
          curl
          jq
          openssl
          just
        ];

        PLAYWRIGHT_BROWSERS_PATH = "${pkgs.playwright-driver.browsers}";
      };
    };
}
