# Refinery implementation plan

This document is the working plan for the automated build server. The old
`refinery` CLI is the behavioural reference: it cloned a Forgejo repository at a
tag or branch, ran `nix build .#docker`, and copied the result to a registry
with `skopeo`. The new version keeps that pipeline and adds projects, triggers,
history, logs and a web UI.

## Goals

- Track Forgejo repositories and build them when a new tag is published.
- Build the project's Nix flake docker output and push it to an OCI registry.
- Show build history, live logs, status and image references.
- Support manual rebuilds and retries.
- Keep the first version self-hosted, single-node and simple to operate.

## Non-goals for the first version

- Multi-node build clusters and remote runners.
- Building arbitrary untrusted repositories.
- A general-purpose CI system with arbitrary shell steps.
- Registry mirrors, vulnerability scanning or SBOM generation.
- Live OAuth sync with Forgejo; a token is enough to list refs.

## Product model

### Project

A project is one repository-to-image mapping.

| Field | Meaning |
|---|---|
| `name` | Display name |
| `slug` | Stable URL/id suffix |
| `repo_owner`, `repo_name` | Forgejo owner and repository |
| `default_branch` | Branch used for branch builds and polls |
| `nix_target` | Flake attribute, default `.#docker` |
| `image` | Target image, for example `git.example.com/owner/app` |
| `registry_username` / `registry_password` | Write-only credentials |
| `tag_pattern` | Optional regex; only matching tags trigger builds |
| `build_tags` | Build published tags automatically |
| `build_branches` | Build default-branch pushes automatically |
| `promote_latest` | Also tag a successful build as `:latest` |
| `enabled` | Pause triggers without deleting history |
| `created`, `updated` | Timestamps |

### Build

A build is one execution for one ref and commit.

| Field | Meaning |
|---|---|
| `id` | Build id |
| `project_id` | Owning project |
| `trigger` | `webhook`, `poll`, `manual`, `retry` |
| `ref_type` | `tag`, `branch`, `commit` |
| `ref_name` | Tag or branch name |
| `commit_sha` | Resolved commit |
| `version` | Image version, normally the tag without a leading `v` |
| `status` | `queued`, `running`, `success`, `failed`, `canceled` |
| `error` | Last failure message |
| `image_ref` | Primary pushed image reference |
| `image_digest` | Registry digest |
| `latest` | Whether `:latest` was promoted |
| `log_path` | Log file under the data directory |
| `started_at`, `finished_at` | Execution timestamps |
| `created`, `updated` | Timestamps |

Builds are deduplicated with a unique key on
`(project_id, ref_type, commit_sha)` while a build is queued or running.

### Build log

Logs live on disk in the data directory, not in the database. The database
stores the path and the build page streams the file over SSE. This keeps SQLite
small and allows large Nix logs.

## Pipeline

```
trigger ──► resolve project/ref ──► create build ──► build.run job
                                                        │
                        ┌───────────────────────────────┘
                        ▼
             workspace + git checkout
                        │
                        ▼
        nix build --no-link --print-out-paths <target>
                        │
                        ▼
        skopeo copy docker-archive:<path> docker://<image>:<tag>
                        │
                        ▼
             persist digest + status + log
                        │
                        ▼
              SSE event + notification
```

### Trigger resolution

- **Webhook** — `POST /api/v1/webhooks/forgejo`. Verify the HMAC signature when
  a webhook secret is configured. Handle `push` events. A tag push produces a
  tag build; a push to the project default branch produces a branch build when
  enabled.
- **Poll** — every `forgejo.tag_poll_interval`, list tags through the Forgejo
  API for enabled projects with `build_tags`, and enqueue tags not seen before.
  Store `last_seen_tag`/`last_polled_at` on the project.
- **Manual** — `POST /api/v1/projects/:id/builds` with an explicit ref. This is
  also the retry path.

### Build tags

- Projects use `MAJOR.MINOR.PATCH` tags such as `0.20.0`. The version parser
  accepts an optional leading `v` for older projects.
- Tag build: for a strict `MAJOR.MINOR.PATCH` tag the recorded `version` is the
  normalised tag and the image tag is the original safe tag name. For example
  `0.20.0` pushes `:0.20.0` and records version `0.20.0`; `v0.20.0` pushes
  `:v0.20.0` and records version `0.20.0`.
- When tag polling is implemented it will sort matching tags with semantic
  version comparison and only queue versions newer than the last seen tag.
- Branch build: image tag is `branch-<sanitized-branch>`.
- `promote_latest` copies the pushed image to `:latest` after a successful
  push, but only when the build is the newest available semver tag and its
  version is newer than the project's `latest_version`. Building an older tag
  after a newer one never moves `latest` backwards.

## Schema

Projects shipped as `00002_projects.sql` and builds shipped as
`00003_builds.sql`.

### Projects (implemented)

```sql
CREATE TABLE projects (
    id TEXT PRIMARY KEY,
    slug TEXT NOT NULL UNIQUE CHECK(slug<>''),
    name TEXT NOT NULL CHECK(name<>''),

    repo_owner TEXT NOT NULL CHECK(repo_owner<>''),
    repo_name TEXT NOT NULL CHECK(repo_name<>''),
    default_branch TEXT NOT NULL DEFAULT 'main',

    nix_target TEXT NOT NULL DEFAULT '.#docker',
    image TEXT NOT NULL CHECK(image<>''),

    registry_username TEXT NOT NULL DEFAULT '',
    registry_password TEXT NOT NULL DEFAULT '',

    tag_pattern TEXT NOT NULL DEFAULT '',
    build_tags INTEGER NOT NULL DEFAULT 1,
    build_branches INTEGER NOT NULL DEFAULT 0,
    promote_latest INTEGER NOT NULL DEFAULT 0,
    enabled INTEGER NOT NULL DEFAULT 1,

    last_seen_tag TEXT NOT NULL DEFAULT '',
    last_polled_at INTEGER NOT NULL DEFAULT 0,

    latest_version TEXT NOT NULL DEFAULT '',

    created INTEGER NOT NULL,
    updated INTEGER NOT NULL
);

CREATE INDEX idx_projects_repo ON projects(repo_owner, repo_name);
```

### Builds (implemented)

UX note: builds are applied as `00003_builds.sql`; the sketch below documents
the shipped shape.

```sql
CREATE TABLE builds (
    id TEXT PRIMARY KEY,
    project_id TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,

    trigger TEXT NOT NULL,
    ref_type TEXT NOT NULL,
    ref_name TEXT NOT NULL,
    commit_sha TEXT NOT NULL,
    version TEXT NOT NULL DEFAULT '',

    status TEXT NOT NULL DEFAULT 'queued',
    error TEXT NOT NULL DEFAULT '',

    image_ref TEXT NOT NULL DEFAULT '',
    image_digest TEXT NOT NULL DEFAULT '',
    latest INTEGER NOT NULL DEFAULT 0,

    log_path TEXT NOT NULL DEFAULT '',
    started_at INTEGER NOT NULL DEFAULT 0,
    finished_at INTEGER NOT NULL DEFAULT 0,
    created INTEGER NOT NULL,
    updated INTEGER NOT NULL
);

CREATE INDEX idx_builds_project_created ON builds(project_id, created DESC);
CREATE INDEX idx_builds_status ON builds(status);
CREATE UNIQUE INDEX idx_builds_active_ref ON builds(project_id, ref_type, commit_sha)
    WHERE status IN ('queued', 'running');
```

## API

All endpoints are under `/api/v1`.

### Projects

- `GET /projects` — list projects.
- `POST /projects` — create. Admin only.
- `GET /projects/:projectId` — project details.
- `PATCH /projects/:projectId` — update settings. Admin only.
- `DELETE /projects/:projectId` — delete project and history. Admin only.
- `POST /projects/:projectId/builds` — manual build from `{ refType, ref }`.
- `GET /projects/:projectId/builds` — paged build history.
- `POST /projects/:projectId/poll` — run a tag poll now.

### Builds

- `GET /builds` — all builds, paged and filterable by project/status.
- `GET /projects/:projectId/builds` — build history for a project.
- `GET /builds/:buildId` — details.
- `POST /projects/:projectId/builds` — queue a manual build from
  `{ refType, refName }`.
- `GET /builds/:buildId/log` — plain-text build log.
- `POST /builds/:buildId/retry` — enqueue a new build for the same ref.

### Forgejo

- `GET /forgejo/repositories` — every repository visible to the configured
  token, or the public repositories of `forgejo.username`.
- `GET /forgejo/repositories/:owner/:repo/tags` — tags for the manual build
  picker.
- `GET /forgejo/repositories/:owner/:repo/branches` — branches for the manual
  build picker.

### Webhook

- `POST /webhooks/forgejo` — Forgejo push/tag webhook.

### Events

- `build-updated` — status and metadata changes.
- `build-log` — appended log lines for the build page.
- `project-updated` — project settings or poll state changes.

## Build runner

Create a `build` package with a small runner seam:

```go
type Runner interface {
    Run(ctx context.Context, req BuildRequest, log io.Writer) (BuildResult, error)
}
```

The host runner executes:

1. Create a temp workspace under `build.work_dir` (or the data directory).
2. `git clone --depth 1 <clone-url> <workspace>`.
3. `git fetch --tags` and `git checkout tags/<tag>` or
   `git checkout <branch>`.
4. `nix build --no-link --print-out-paths <nix_target>`.
5. `skopeo copy --insecure-policy docker-archive:<path>
   docker://<image>:<tag> --dest-username ... --dest-password ...`.
6. Optional `skopeo copy docker://<image>:<tag> docker://<image>:latest`.
7. Remove the workspace.

Use a restrictive Git environment like the old CLI:

```
GIT_CONFIG_SYSTEM=/dev/null
GIT_CONFIG_GLOBAL=/dev/null
GIT_CONFIG_NOSYSTEM=1
GIT_TERMINAL_PROMPT=0
GIT_ASKPASS=/bin/false
```

Private repositories need a documented credential path: a Forgejo token used
for HTTPS basic auth, or an SSH deploy key. Do not put credentials in the clone
URL stored in the database.

The runner must support context cancellation, a build timeout, and log
streaming. A future container runner implements the same interface.

## Frontend

- `/` — dashboard: recent builds, status counts, empty state for no projects.
- `/projects` — project list and create action.
- `/projects/:id` — project settings, trigger state, available versions with
  refresh and one-click tag builds, build history, build now.
- `/builds` — all builds with status filters.
- `/builds/:id` — build detail with live SSE log streaming and retry/cancel.
- `/server` and `/server/jobs` — kept infrastructure.
- `/notifications` and `/users/:id/settings` — kept infrastructure.

Regenerate the client with `just gen` after changing handlers.

## Phases

### Phase 0 — cleanup (done)

- Gut the Watchbook media domain.
- Keep config, database, auth, jobs, tasks, broker, notifications, API and UI
  shell.
- Rewrite README, architecture and this plan.
- Verify `go build ./...`, `go test ./...`, `npm run check` and `npm run build`.

### Phase 1 — projects

Status: implemented. The `00002_projects.sql` migration, repository, service,
CRUD API and project pages are in place.

- Add the projects migration and repository/service/API.
- Project list, create, edit and delete UI.
- Write-only registry credentials and safe API responses.
- Empty states and validation.

### Phase 2 — manual builds and runner

Status: implemented for manual builds. The Forgejo repository browser is also
available from the create-project dialog.

- Add the builds migration and build model.
- Add the Forgejo client (repo metadata, tags, branches).
- Add the host runner and `build.run` job.
- Persist logs, stream them to the build page.
- Manual build, cancel and retry.

Implemented: migration `00003_builds.sql`, project build history, manual build
dialog, retry, host runner, build log viewer with polling, Forgejo repository
picker, and project creation prefill. Cancellation of a running process is not
implemented yet.

### Phase 3 — triggers

Status: implemented.

- Forgejo webhook endpoint at `POST /api/v1/webhooks/forgejo`. Verification
  uses the project's per-project `webhook_secret`; unsigned or incorrectly
  signed webhooks are ignored. Each project page has copy and refresh controls
  for the secret.
- Push events build matching projects based on `enabled`, `build_tags`,
  `build_branches`, `default_branch` and `tag_pattern`.
- Tag polling runs at `forgejo.tag_poll_interval`, sorts
  `MAJOR.MINOR.PATCH` tags semantically and queues versions newer than
  `last_seen_tag`. The first poll records the newest tag as a baseline instead
  of replaying every historic version.
- `build_tags`, `build_branches`, `tag_pattern` and `promote_latest` are
  enforced.
- Build success/failure sends an in-app notification to admins and an ntfy
  message when ntfy is configured. Generic admin job-failure notifications are
  suppressed for builds to avoid duplicates.

### Phase 4 — hardening

- Add a database-backed `registries` model (name, base path, username,
  password) and let projects reference an entry. No encryption. Implemented;
  see `docs/REGISTRY_SETTINGS.md`.
- Add build retention and log cleanup.
- Keep the FIFO job worker as the default. Add explicit per-build concurrency
  only when `build.max_concurrent` is implemented.
- Bound concurrency with `build.max_concurrent`.
- Add build timeout, disk-space checks and workspace cleanup on boot.
- Add a containerized runner option.

## Reuse map from Watchbook

| Watchbook piece | Refinery use |
|---|---|
| `config/` | Keep, trimmed to core, Forgejo and build settings |
| `database/` | Keep engine, users, tokens, jobs, notifications, activity |
| `database/dup` | Keep migration runner |
| `service/auth.go` | Keep OIDC, JWT, quick connect, SSE tokens |
| `service/user.go` | Keep users and API tokens; drop images |
| `service/job.go`, `service/task.go` | Keep persisted jobs and cron |
| `service/notification*.go` | Keep notification center and ntfy |
| `tools/broker` | Keep SSE fan-out |
| `tools/query` | Keep generic filter/sort parser for paged lists |
| `apis/auth.go`, `apis/user.go`, `apis/job.go`, `apis/system.go` | Keep |
| `web/` shell, shadcn UI, login, account, jobs | Keep |
| `flake.nix` | Keep backend, web and docker outputs |
| Media domain, metadata, downloads, parser, probe, images | Removed |

## Open decisions

1. **Private repository auth** — Forgejo token over HTTPS or SSH deploy key?
   The token is simpler; the deploy key avoids exposing an account token.
2. **Registry credentials** — plaintext SQLite initially, or a dedicated
   encryption key from config/environment from day one? The long-term home is a
   database-backed settings model managed from the UI, not `config.toml`.
3. **Branch builds** — default off; confirm which branches matter.
4. **Image tags** — keep the raw tag (`v1.2.3`) or normalise
   (`1.2.3`, `v1.2.3`, `latest`)?
5. **Multiple images per project** — one project per image for now, or a build
   matrix from the start?
6. **Build retention** — how many successful builds and log files to keep?
7. **Trust model** — only build tags from configured projects, or allow any
   signed webhook ref?
8. **Latest promotion** — automatic per project or manual only?
