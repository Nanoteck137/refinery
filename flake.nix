{
  description = "Refinery - automated Nix builds and Docker image publishing";

  inputs = {
    nixpkgs.url      = "github:NixOS/nixpkgs/nixos-unstable";
    flake-utils.url  = "github:numtide/flake-utils";

    gitignore.url = "github:hercules-ci/gitignore.nix";
    gitignore.inputs.nixpkgs.follows = "nixpkgs";

    versionctl.url = "github:nanoteck137/versionctl/0.3.0";
  };

  outputs = { self, nixpkgs, flake-utils, gitignore, ... }@inputs:
    flake-utils.lib.eachDefaultSystem (system:
      let
        overlays = [];
        pkgs = import nixpkgs {
          inherit system overlays;
        };

        version = pkgs.lib.strings.fileContents "${self}/version";
        fullVersion = ''${version}-${self.dirtyShortRev or self.shortRev or "dirty"}'';

        backend = pkgs.buildGoModule {
          pname = "refinery";
          version = fullVersion;
          src = ./.;
          subPackages = ["cmd/refinery"];

          ldflags = [
            "-X github.com/nanoteck137/refinery.Version=${version}"
            "-X github.com/nanoteck137/refinery.Commit=${self.dirtyRev or self.rev or "no-commit"}"
          ];

          vendorHash = null;

          nativeBuildInputs = [ pkgs.makeWrapper ];

          postFixup = ''
            wrapProgram $out/bin/refinery --prefix PATH : ${pkgs.lib.makeBinPath [
              pkgs.nix
              pkgs.git
              pkgs.skopeo
            ]}
          '';
        };

        web = pkgs.buildNpmPackage {
          name = "refinery-web";
          version = fullVersion;

          src = gitignore.lib.gitignoreSource ./web;
          npmDepsHash = "sha256-G5B8WKsv/IG5mv8AhdEUn8xPEysP2eL2+qPe2UZWx1M=";

          PUBLIC_VERSION = version;
          PUBLIC_COMMIT = self.dirtyRev or self.rev or "no-commit";
          PUBLIC_API_ADDRESS = "";

          installPhase = ''
            runHook preInstall
            cp -r build $out/
            runHook postInstall
          '';
        };

        docker = pkgs.dockerTools.buildLayeredImage {
          name = "refinery";
          tag = fullVersion;

          contents = [
            pkgs.dockerTools.caCertificates
            web
            backend
          ];

          extraCommands = ''
            mkdir -p data
          '';

          config = {
            Entrypoint = [ "/bin/refinery" ];
            Cmd = [ "serve" ];
            WorkingDir = "/data";

            ExposedPorts = {
              "3000/tcp" = {};
            };

            Env = [
              "REFINERY_WEB=${web}"
              "REFINERY_DATA_DIR=/data"
            ];
          };
        };
      in
      {
        packages = {
          default = backend;
          inherit backend web docker;
        };

        devShells.default = pkgs.mkShell {
          buildInputs = with pkgs; [
            air
            go
            gopls
            nodejs
            just
            sqlite
            nix
            git
            skopeo
            tailwindcss_4

            inputs.versionctl.packages.${system}.default
          ];
        };
      }
    );
}
