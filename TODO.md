# Refinery TODO

The detailed plan lives in [docs/PLAN.md](docs/PLAN.md). This file is the short
working list.

## Current

- [x] Remove the Watchbook media domain and keep the infrastructure
- [x] Split configuration into core, Forgejo and build settings
- [x] Fresh core migration and regenerated API client
- [x] Rebrand the frontend shell to Refinery
- [x] Write architecture and implementation plan
- [x] Add the `projects` migration, repository, service and API
- [x] Project list, create dialog and project settings page
- [x] Forgejo client and repository picker for project creation
- [x] Add the `builds` migration and build model
- [x] Manual build, retry and build queue integration
- [x] Host runner: clone, `nix build`, `skopeo copy`
- [x] Build log persistence and live SSE log viewer
- [x] Project versions list with refresh and one-click tag builds
- [x] Forgejo webhook with signature verification
- [x] Per-project webhook secrets with copy and refresh controls
- [x] Repository avatars and manual metadata refresh
- [x] Tag polling task (semantic-version ordering for `MAJOR.MINOR.PATCH` tags)
- [x] Wire build notifications: in-app notification-center entries and ntfy on
      success/failure
- [x] Latest promotion guard: only the newest semver tag can promote, and
      `latest` never moves backwards
- [ ] End-to-end latest promotion test
- [x] Live build log streaming over SSE
- [ ] Add explicit build concurrency controls if needed. The current job worker
      is FIFO and single-threaded, so `build.max_concurrent` is not enforced.
- [x] Add a database-backed registries table (name, base path, username,
      password) and let projects reference an entry. No encryption. See
      `docs/REGISTRY_SETTINGS.md`.

## Open decisions

- Private repository auth: Forgejo token over HTTPS or SSH deploy key.
- Whether branch builds are needed, and which branches.
- Image tag normalisation (`v1.2.3`, `1.2.3`, `latest`).
- One image per project or a build matrix.
- Build and log retention policy.
- Build trust model for webhook refs.
- Automatic or manual `latest` promotion.
