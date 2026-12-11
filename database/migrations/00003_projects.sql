-- NOTE(patrik): Final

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
