-- NOTE(patrik): Webhook targets for image update notifications.

CREATE TABLE webhook_targets (
    id TEXT PRIMARY KEY,

    name TEXT NOT NULL CHECK(name<>''),
    url TEXT NOT NULL CHECK(url<>''),
    secret TEXT NOT NULL CHECK(secret<>''),
    enabled INTEGER NOT NULL DEFAULT 1,

    created INTEGER NOT NULL,
    updated INTEGER NOT NULL
);

CREATE INDEX idx_webhook_targets_name ON webhook_targets(name);

CREATE TABLE project_webhook_targets (
    project_id TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    target_id TEXT NOT NULL REFERENCES webhook_targets(id) ON DELETE CASCADE,

    PRIMARY KEY(project_id, target_id)
);

CREATE INDEX idx_project_webhook_targets_target
    ON project_webhook_targets(target_id);
