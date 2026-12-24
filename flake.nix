{
  description = "Go + templ + Tailwind v4 development environment for blog.thein3rovert.dev";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs";

  outputs =
    { self, nixpkgs }:
    let
      supportedSystems = [
        "x86_64-linux"
        "aarch64-linux"
        "x86_64-darwin"
        "aarch64-darwin"
      ];
      forAllSystems =
        f:
        nixpkgs.lib.genAttrs supportedSystems (
          system:
          f {
            pkgs = import nixpkgs { inherit system; };
          }
        );
    in
    {
      devShells = forAllSystems (
        { pkgs }:
        {
          default = pkgs.mkShell {
            GOTOOLCHAIN = "local";
            packages = with pkgs; [
              go
              templ
              air
              tailwindcss_4
              gnumake
              podman-compose
            ];
            shellHook = ''
              echo "----------------------------------------------"
              echo "Welcome to blog.thein3rovert.dev Go Dev Shell!"
              echo "Go: $(go version)"
              echo "templ: $(templ version)"
              echo "----------------------------------------------"
            '';
          };
        }
      );
    };
}
