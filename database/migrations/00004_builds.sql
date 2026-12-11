-- NOTE(patrik): Final

-- Builds record each attempt to build and publish a project ref.
CREATE TABLE builds (
    id TEXT PRIMARY KEY,
    project_id TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,

    trigger_type TEXT NOT NULL,
    ref_type TEXT NOT NULL,
    ref_name TEXT NOT NULL,
    commit_sha TEXT NOT NULL,
    version TEXT NOT NULL DEFAULT '',
    image_tag TEXT NOT NULL DEFAULT '',

    status TEXT NOT NULL DEFAULT 'queued',
    error TEXT NOT NULL DEFAULT '',

    image_ref TEXT NOT NULL DEFAULT '',
    image_digest TEXT NOT NULL DEFAULT '',
    promoted_latest INTEGER NOT NULL DEFAULT 0,

    log_path TEXT NOT NULL DEFAULT '',
    started_at INTEGER NOT NULL DEFAULT 0,
    finished_at INTEGER NOT NULL DEFAULT 0,
    created INTEGER NOT NULL,
    updated INTEGER NOT NULL
);

CREATE INDEX idx_builds_project_created ON builds(project_id, created DESC);
CREATE INDEX idx_builds_status ON builds(status);
CREATE UNIQUE INDEX idx_builds_active_ref
    ON builds(project_id, ref_type, commit_sha)
    WHERE status IN ('queued', 'running');
