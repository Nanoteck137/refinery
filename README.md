# Refinery

Refinery is a self-hosted build server for my software. It watches Forgejo
repositories, builds a Nix flake's Docker output when a new version is
published, and pushes the image to an OCI registry.

> **Forge webhook note** (for `~/projects/forge`)
>
> Refinery accepts webhooks at
> `POST http://<refinery-host>:3000/api/v1/webhooks/forgejo`. Set
> `forgejo.webhook_secret` in Refinery's `config.toml`, then send:
>
> - `Content-Type: application/json`
> - `X-Forgejo-Signature: <hex HMAC-SHA256 of the raw request body using the secret>`
>   (a `sha256=` prefix is also accepted)
> - body:
>
> ```json
> {
>   "ref": "refs/tags/0.20.0",
>   "after": "<commit sha>",
>   "repository": {
>     "name": "tunebook",
>     "full_name": "nanoteck137/tunebook",
>     "owner": { "login": "nanoteck137" }
>   }
> }
> ```
>
> Branch pushes use `refs/heads/main`. A create event may instead send
> `ref_type` (`tag`/`branch`), `ref` (name only) and `sha`; both forms are
> accepted. Tag pushes should use `MAJOR.MINOR.PATCH` names. `deleted` events
> are ignored. Signing in Go:
>
> ```go
> mac := hmac.New(sha256.New, []byte(secret))
> mac.Write(body)
> signature := hex.EncodeToString(mac.Sum(nil))
> req.Header.Set("X-Forgejo-Signature", signature)
> ```
>
> If the secret is empty, unsigned webhooks are accepted (development only).

The project now has authentication, users, API tokens, projects, the persisted
job queue, Forgejo repo browsing, manual builds, build history/logs, webhook
triggers, tag polling and the SvelteKit UI. See [docs/PLAN.md](docs/PLAN.md).

## Stack

- **Backend:** Go, SQLite (`sqlx` + `goqu`), `pyrin` HTTP/router, typed REST API
- **Frontend:** SvelteKit, shadcn-svelte, Tailwind CSS
- **Jobs:** persisted FIFO job queue + cron-style scheduled tasks
- **Auth:** OIDC providers, quick-connect codes, JWT sessions and API tokens
- **Builds:** Nix flake docker output + `skopeo` registry push
- **Tooling:** Nix dev shell, `just`, `air` for backend reloads, API client
  generation through `pyrin/spark`

## Quick start

```bash
cp config.example.toml config.toml
# edit config.toml: data_dir, jwt_secret and at least one OIDC provider

just gen          # generate misc/pyrin.json and web/src/lib/api
just web          # frontend on http://localhost:5173
just              # backend with air on http://localhost:3000
```

Run the two commands in separate terminals. The first user to sign in through
an OIDC provider becomes the super user.

For a production build:

```bash
just web-build
go build -o refinery ./cmd/refinery
./refinery serve
# serve web/build via `web = "/path/to/web/build"` in config.toml
```

Or build the Docker image with Nix:

```bash
nix build .#docker
```

## Development

### Prerequisites

- Go 1.24 or newer
- Node.js and npm
- `just`
- `air` for backend reloads, or use `go run ./cmd/refinery serve`
- Nix users can use the provided dev shell instead of installing tooling
  globally (`direnv allow` or `nix develop`)

### Setup

```bash
cp config.example.toml config.toml
# set data_dir, jwt_secret and an OIDC provider
just gen
```

`just gen` writes `misc/pyrin.json` and regenerates the TypeScript API client.
Do not edit `misc/pyrin.json` or `web/src/lib/api` manually; change the Go API
types and run `just gen`.

### Run locally

```bash
just          # backend with air on http://localhost:3000
just web      # frontend on http://localhost:5173
```

### Checks

```bash
just web-check
just web-build

go build ./...
go vet ./...
go test ./...
```

`just test` runs the package list used by the project. `go test ./...` is also
safe and includes all packages.

### Database and migrations

SQLite migrations live in `database/migrations` and run automatically when the
server starts. Create a new numbered migration instead of editing an applied
one.

## Project layout

```
apis/        REST handlers and SSE
app/         application wiring and service lifecycle
config/      TOML/env configuration
database/    SQLite access, repositories and migrations
docs/        architecture and implementation plan
jobs/        persisted background jobs
service/     business services
tasks/       scheduled tasks that enqueue jobs
tools/       broker, query parser and helpers
types/       shared API types
web/         SvelteKit frontend
```

## Status

- [x] Clean foundation: config, migrations, auth, users, API tokens, server
- [x] Persisted jobs, scheduled tasks, SSE broker, notifications
- [x] SvelteKit shell, login, account, server overview, job queue
- [x] Watchbook media domain removed
- [x] Project model, CRUD API and UI
- [x] Forgejo repository browser and project prefill
- [x] Build model, manual builds, retries and build history
- [x] Host runner: clone, `nix build`, `skopeo copy`, build logs
- [x] Available versions list with refresh and one-click tag builds
- [x] Forgejo webhook and tag polling triggers
- [x] Build success/failure notifications (in-app + ntfy)
- [x] Live build log streaming over SSE
- [x] Latest promotion guard (newest semver only, never downgrade)
- [x] Database-backed registries with per-project registry selection
- [ ] Latest promotion, notifications and live log streaming
- [ ] Retention, concurrency and hardening

## Documentation

- [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) — system architecture
- [docs/PLAN.md](docs/PLAN.md) — product model, schema, API and phases
- [docs/REGISTRY_SETTINGS.md](docs/REGISTRY_SETTINGS.md) — registry credential model
- [docs/PROXMOX_LXC.md](docs/PROXMOX_LXC.md) — Proxmox LXC deployment
- [TODO.md](TODO.md) — current work and open decisions
