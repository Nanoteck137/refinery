# Registry settings plan

Status: implemented.

## Goal

Move registry credentials out of `config.toml` into a database-backed
**registry** table. A registry entry describes one credentials + base path pair
(for example `forgejo.nanoteck137.net/nanoteck137`) and projects reference an
entry. No encryption is planned; credentials are plaintext SQLite protected by
filesystem permissions.

## Model

```text
Registry (named credential + base path)
    ▲
    │ registry_id
Project
    │ image (relative name)
    ▼
forgejo.nanoteck137.net/nanoteck137/refinery-test-images:0.20.0
```

Example registry:

| name | base_path | username | password |
|---|---|---|---|
| nanoteck137 | forgejo.nanoteck137.net/nanoteck137 | nanoteck137 | `<token>` |

A project points to that registry and stores only its image name, for example
`refinery-test-images`. The build constructs the full target as:

```text
<registry.base_path>/<project.image>:<tag>
```

Projects without a registry keep working only if their `image` is already a
full image reference; they have no push credentials.

## Decisions

- **Model:** named registry entries with a base path and credentials. Projects
  reference one registry entry.
- **Image:** project `image` is relative to the registry base path, e.g.
  `refinery-test-images`. The full target is
  `<registry.base_path>/<image>:<tag>`.
- **Old project credential columns:** remove them from the baseline schema.
  At that time the project had not been released, so the baseline migrations
  were edited directly and the development database was recreated.
- **Config:** ignored. Remove registry credential fields from `config.toml`,
  `config.example.toml`, `BuildConfig`, and the build service fallback.
- **Storage:** plaintext SQLite, no encryption.
- **UI:** a dedicated **Server → Registries** page.
- **Password:** blank on save keeps the current password. A separate clear
  action removes it.
- **Secrets in API:** never return the password. Return `hasPassword` instead.
- **Deletion:** a registry in use by projects cannot be deleted.

## Schema

Because migrations were not final at that point, the baseline was edited
directly. These migrations are now final; future schema changes use new files:

```text
00001_core.sql        users, identities, tokens, jobs, activity, notifications
00002_registries.sql  registries
00003_projects.sql    projects (registry_id, no credential columns)
00004_builds.sql      builds
```

`00002_registries.sql`:

```sql
CREATE TABLE registries (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL UNIQUE CHECK(name<>''),
    base_path TEXT NOT NULL UNIQUE CHECK(base_path<>''),

    username TEXT NOT NULL DEFAULT '',
    password TEXT NOT NULL DEFAULT '',

    created INTEGER NOT NULL,
    updated INTEGER NOT NULL
);
```

`00003_projects.sql` (replaces the old projects migration):

```sql
CREATE TABLE projects (
    id TEXT PRIMARY KEY,
    slug TEXT NOT NULL UNIQUE CHECK(slug<>''),
    name TEXT NOT NULL CHECK(name<>''),

    repo_owner TEXT NOT NULL CHECK(repo_owner<>''),
    repo_name TEXT NOT NULL CHECK(repo_name<>''),
    default_branch TEXT NOT NULL DEFAULT 'main',

    registry_id TEXT REFERENCES registries(id) ON DELETE RESTRICT,
    image TEXT NOT NULL CHECK(image<>''),
    nix_target TEXT NOT NULL DEFAULT '.#docker',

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
CREATE INDEX idx_projects_registry_id ON projects(registry_id);
```

The development database (`work/data.db`) was deleted and recreated after the
migration changes. The test project/build history was lost.

## Repository

Add `database/registry.go`:

```go
type Registry struct {
    Id       string
    Name     string
    BasePath string
    Username string
    Password string
    Created  int64
    Updated  int64
}
```

Methods: create, update, delete, get by id, list, count, and an in-use check
for delete protection.

Projects add `RegistryId sql.NullString` and query it.

## Service

Add `service/registry.go`:

- `GetAll`, `Get`, `Create`, `Update`, `Delete`.
- Delete refuses with a clear error when projects reference the entry.
- Password semantics:
  - `clearPassword = true`: store empty.
  - `password` non-empty: replace.
  - `password` empty and `clearPassword = false`: keep current.
- Credentials are never returned by the public API.

## API

Admin-only:

- `GET /api/v1/registries`
- `POST /api/v1/registries`
- `GET /api/v1/registries/:registryId`
- `PATCH /api/v1/registries/:registryId`
- `DELETE /api/v1/registries/:registryId`

Registry data returned to the UI:

```json
{
  "id": "…",
  "name": "nanoteck137",
  "basePath": "forgejo.nanoteck137.net/nanoteck137",
  "username": "nanoteck137",
  "hasPassword": true,
  "created": "…",
  "updated": "…"
}
```

Project data gains `registryId`, `registryName`, `registryBasePath`, and a
computed `fullImage`. Project create/update bodies gain `registryId`.

Invalidate `data:registries` and `data:projects` through the global
`data-changed` SSE event.

## Build resolution

`BuildService` resolves the target image as follows:

1. Load the project.
2. If `registry_id` is set, load the registry.
3. Full image = `registry.base_path + "/" + project.image`.
4. Credentials = registry username/password.
5. If no registry is set, use `project.image` as the full image and no
   credentials.

The config fallback and per-project credential fields are no longer used by
build execution.

## UI

### Server → Registries

A new page listing registry entries with:

- Name
- Base path
- Username
- Password state (`Set` / `Not set`)
- Create, edit and delete actions

Password field behavior: blank keeps the current value; a Clear action removes
it. Deleting a registry that is in use shows an error.

### Project form

- Add a **Registry** select.
- Show the selected registry's base path as a prefix.
- The image field becomes the relative image name, e.g.
  `refinery-test-images`.
- Show the computed full image as a preview.
- Existing projects can be assigned to a registry by editing them.

## Migration of existing data

The dev database was recreated, so there is no automatic migration. Create
the first registry entry through the UI and assign it when adding projects.

## Security note

Credentials are plaintext in SQLite. This is intentional. The database file
should be readable only by the refinery service user, and backups contain the
credentials.

## Implementation steps

1. Rewrite the baseline migrations: registries, projects with `registry_id`,
   builds.
2. Add the registry repository and service, including password semantics and
   delete protection.
3. Update the project repository/service for `registry_id` and remove
   credential fields.
4. Add the registry API and generated client.
5. Switch `BuildService` to registry-based image/credential resolution.
6. Remove config credential fields and the build fallback.
7. Add Server → Registries UI, registry dialogs and the project registry
   selector.
8. Reset `work/data.db`, recreate the registry entry, and recreate test
   projects.
9. Update README, TODO and architecture docs.

## Open questions

None. The model and migration strategy are decided.
