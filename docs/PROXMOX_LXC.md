# Proxmox LXC deployment

The [README](../README.md#proxmox-lxc-example) contains an example NixOS
Proxmox LXC configuration to copy into your own dotfiles/infrastructure flake.
This document covers deploying it.

## Build the tarball

From the flake that defines the example `nixosConfigurations.refinery`:

```sh
nix build .#nixosConfigurations.refinery.config.system.build.tarball
```

`result` is a Proxmox-compatible NixOS tarball (`tar.xz`).

## Create the container

Upload the tarball to a Proxmox storage that supports container templates, then
create the container with it. For example, using `pct`:

```sh
pct create 200 local:vztmpl/refinery-....tar.xz \
  --hostname refinery \
  --memory 2048 \
  --cores 2 \
  --rootfs local-lvm:20 \
  --net0 name=eth0,bridge=vmbr0,ip=dhcp \
  --unprivileged 1 \
  --features nesting=1
pct start 200
```

`nesting=1` is recommended so Nix can run builds inside the container.

## First boot

The image creates `/var/lib/refinery/config.toml` from
`config.example.toml` on first start and generates a random `jwt_secret`.

Edit the config inside the container:

```sh
pct enter 200
nano /var/lib/refinery/config.toml
systemctl restart refinery
```

Set at least:

- `data_dir = "/var/lib/refinery"`
- `build.work_dir = "/var/lib/refinery/builds"` so build clones do not land in
  tmpfs
- real OIDC provider values
- `forgejo.base_url`, `forgejo.username`, and `forgejo.token` for private
  repositories/polling
- optional ntfy settings

The web UI is served on port `3000`. The service uses
`REFINERY_WEB` from the flake, so the `web` config key can stay empty.

## Builds inside the container

The LXC configuration:

- disables the Nix sandbox (`nix.settings.sandbox = false`) because builds run
  inside an unprivileged container
- adds `refinery` to `nix.settings.trusted-users`
- runs the Refinery service as the `refinery` user
- stores the database and build logs under `/var/lib/refinery`

The backend wrapper includes `nix`, `git`, and `skopeo` in its `PATH`.

## Notes

- Root console login is intentionally passwordless (`users.users.root.hashedPassword = ""`).
  SSH still rejects empty passwords by default. Prefer `pct enter <vmid>` for
  routine admin access; set a real root password if the console is exposed.
- The generated `jwt_secret` is only written into the runtime config file, not
  into the Nix store.
- Config changes require a service restart.
- Registry credentials are managed in the Refinery database, not the config.
