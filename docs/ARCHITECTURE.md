# Refinery architecture

Refinery turns published Git versions into built Docker images. It watches
Forgejo repositories, builds a Nix flake output in an isolated workspace, and
pushes the resulting image to an OCI registry.

```
Forgejo webhook ─┐
Tag poll ────────┼──► Build queue ──► Nix build ──► skopeo copy ──► Registry
Manual request ──┘                         │
                                           ▼
                                    Build log + status
                                     (SQLite + SSE)
```

The repository started as a copy of Watchbook. The media domain was removed and
the infrastructure was kept: configuration, SQLite and migrations, OIDC auth,
users and API tokens, the persisted job queue, the cron scheduler, the SSE
broker, the typed Pyrin API, and the SvelteKit shell.

## Layers

| Layer | Location | Responsibility |
|---|---|---|
| API | `apis/` | HTTP handlers, validation, response shaping, SSE |
| Application | `app/` | Service wiring and lifecycle |
| Services | `service/` | Business logic, build orchestration, notifications |
| Repositories | `database/` | SQL queries and migrations |
| Jobs | `jobs/`, `tasks/` | Durable async work and cron schedules |
| Build execution | `build/` | Host runner: Git, Nix and skopeo |
| Forgejo | `forgejo/` | Repository, tag and branch API client |
| Frontend | `web/` | SvelteKit UI and generated API client |
| Tools | `tools/` | Broker, query parser, formatting helpers |

## Kept infrastructure

- **Configuration** — TOML + environment overrides (`REFINERY_*`), validated at
  startup.
- **Database** — SQLite with `sqlx`/`goqu`, WAL mode, embedded migrations.
- **Auth** — OIDC providers, JWT sessions, quick-connect codes, API tokens,
  first user becomes super user.
- **Jobs** — persisted jobs with attempts, retry backoff and restart recovery.
- **Tasks** — cron-scheduled tasks that enqueue jobs.
- **Events** — broker with per-user SSE delivery and typed events.
- **Notifications** — per-user notification center and optional ntfy.
- **API** — Pyrin typed handlers and generated TypeScript client.
- **Frontend** — SvelteKit, shadcn-svelte, Tailwind, login, account, API tokens,
  server overview, job queue, projects, Forgejo repository picker and builds.

## Removed from Watchbook

Movies, series, episodes, metadata providers, release parsing, Prowlarr,
qBittorrent, download/import pipeline, media probing, Jellyfin export, image
buckets, watch tracking, custom lists, recommendations, reports, Meilisearch,
external importers and all media-specific pages and migrations.

## Build flow

1. A trigger is accepted: signed Forgejo webhook, periodic tag poll or a manual
   request.
2. The trigger is resolved to a project, a ref and a commit SHA.
3. A `builds` row is created and a `build.run` job is enqueued. Active builds
   for the same `(project, ref, sha)` are deduplicated with a unique key.
4. A worker creates a temporary workspace, clones the repository with a
   restrictive Git environment, and checks out the ref.
5. The worker runs the project's Nix target, for example
   `nix build --no-link --print-out-paths .#docker`, and captures the docker
   archive path and streamed log.
6. `skopeo copy docker-archive:<path> docker://<image>:<tag>` pushes the image
   with `--dest-username`/`--dest-password`.
7. If configured, the pushed digest is promoted to `:latest` only when this is
   the newest available semver tag and newer than the current
   `project.latest_version`.
8. Build status, image references and log location are persisted. The build
   page streams the log over SSE and receives status updates from the same
   connection.
9. The workspace is removed; the build log is retained according to the
   retention policy.

## Directory layout

```
apis/               REST handlers and SSE
app/                application wiring
build/              Git/Nix/skopeo host runner
config/             TOML/env configuration
database/           SQLite access and migrations
docs/               architecture and implementation plan
forgejo/            Forgejo repository, tag and branch client
jobs/               persisted job implementations
service/            business services
tasks/              scheduled tasks
tools/              broker, query parser, helpers
types/              shared API types
web/                SvelteKit frontend
docs/PLAN.md        product model, schema, API and phases
```

## Design notes

- Registry entries hold a base path and plaintext credentials. Projects
  reference an entry and store a relative image name; the build resolves the
  full target as `<base_path>/<image>`. Projects without a registry use the
  image as a full reference and push without credentials.
- Long-running work is always a persisted job, so a restart does not lose an
  accepted build. A job left in `running` is requeued or failed on boot.
- The job worker processes pending jobs one at a time in insertion order
  (`created`, then SQLite `rowid`). Builds therefore run FIFO and never
  overlap, even when several tags are pushed in quick succession.
- Global SSE `data-changed` events carry a scope (`builds`, `projects`).
  Pages call SvelteKit `depends("data:builds")` / `depends("data:projects")`
  so the layout can invalidate loaders and refresh lists and stats when a
  build or project changes. The build detail page additionally uses a
  build-specific log/status SSE stream.
- Build triggers only create rows and enqueue work; they never run Nix inline.
- Registry credentials are write-only in the API. The initial implementation
  stores them in SQLite; encryption at rest is a hardening phase.
- The build runner is a host process today. The `Runner` seam keeps a
  containerized or remote runner possible without changing the API or queue.
- The UI stays useful as features land: empty states explain the next step
  instead of hiding unfinished sections.
