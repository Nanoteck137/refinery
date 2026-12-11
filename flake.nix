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
    ) // {
      nixosConfigurations.refinery = nixpkgs.lib.nixosSystem {
        system = "x86_64-linux";
        modules = [
          "${nixpkgs}/nixos/modules/virtualisation/proxmox-lxc.nix"

          ({ pkgs, ... }: {
            proxmoxLXC.enable = true;
            proxmoxLXC.manageNetwork = true;

            networking.hostName = "refinery";
            networking.firewall.allowedTCPPorts = [ 3000 ];

            services.openssh.enable = true;

            time.timeZone = "Europe/Stockholm";
            system.stateVersion = "25.05";

            nix.settings.experimental-features = [ "nix-command" "flakes" ];

            # Nix builds run inside an unprivileged Proxmox LXC.
            nix.settings.sandbox = false;
            nix.settings.trusted-users = [ "refinery" ];

            users.groups.refinery = { };
            users.users.refinery = {
              isSystemUser = true;
              group = "refinery";
              home = "/var/lib/refinery";
            };

            # Allow passwordless root login on the Proxmox console.
            # SSH still rejects empty passwords by default.
            users.users.root.hashedPassword = "";

            systemd.services.refinery = {
              description = "Refinery build server";
              wantedBy = [ "multi-user.target" ];
              after = [ "network-online.target" ];
              wants = [ "network-online.target" ];

              environment = {
                REFINERY_WEB = "${self.packages.x86_64-linux.web}";
                REFINERY_DATA_DIR = "/var/lib/refinery";
              };

              preStart = ''
                if [ ! -f /var/lib/refinery/config.toml ]; then
                  ${pkgs.coreutils}/bin/cp ${./config.example.toml} /var/lib/refinery/config.toml
                  ${pkgs.coreutils}/bin/chmod 600 /var/lib/refinery/config.toml
                fi

                if ${pkgs.gnugrep}/bin/grep -q '^jwt_secret = ""' /var/lib/refinery/config.toml; then
                  secret=$(${pkgs.coreutils}/bin/head -c 32 /dev/urandom | ${pkgs.coreutils}/bin/base64)
                  ${pkgs.gnused}/bin/sed -i "s|^jwt_secret = \"\"|jwt_secret = \"$secret\"|" /var/lib/refinery/config.toml
                fi
              '';

              serviceConfig = {
                ExecStart = "${self.packages.x86_64-linux.backend}/bin/refinery serve --config /var/lib/refinery/config.toml";
                User = "refinery";
                Group = "refinery";
                StateDirectory = "refinery";
                WorkingDirectory = "/var/lib/refinery";
                Restart = "on-failure";
                RestartSec = 5;
              };
            };
          })
        ];
      };
    };
}
