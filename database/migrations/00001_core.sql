-- NOTE(patrik): Final

-- Refinery core schema baseline.
-- Do not change this migration after it has shipped. Add a new migration.
CREATE TABLE users (
    id TEXT PRIMARY KEY,
    email TEXT NOT NULL UNIQUE CHECK(email<>''),

    display_name TEXT NOT NULL CHECK(display_name<>''),
    role TEXT NOT NULL,

    picture TEXT,

    created INTEGER NOT NULL,
    updated INTEGER NOT NULL
);

CREATE TABLE user_identities (
    provider TEXT NOT NULL,
    provider_id TEXT NOT NULL,

    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,

    created INTEGER NOT NULL,
    updated INTEGER NOT NULL,

    PRIMARY KEY(provider, provider_id),
    UNIQUE(provider, user_id)
);

CREATE TABLE api_tokens (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,

    name TEXT NOT NULL CHECK(name<>''),

    created INTEGER NOT NULL,
    updated INTEGER NOT NULL
);

CREATE INDEX idx_api_tokens_user_id ON api_tokens(user_id);

CREATE TABLE jobs (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    data TEXT NOT NULL DEFAULT '{}',
    unique_key TEXT,
    status TEXT NOT NULL DEFAULT 'pending',
    error TEXT NOT NULL DEFAULT '',
    attempts INTEGER NOT NULL DEFAULT 0,
    max_attempts INTEGER NOT NULL DEFAULT 1,
    next_attempt_at INTEGER NOT NULL DEFAULT 0,
    created INTEGER NOT NULL,
    updated INTEGER NOT NULL
);

CREATE INDEX idx_jobs_status ON jobs(status);
CREATE INDEX idx_jobs_next_attempt_at ON jobs(status, next_attempt_at);
CREATE UNIQUE INDEX idx_jobs_unique_key_active ON jobs(unique_key)
    WHERE unique_key IS NOT NULL AND status IN ('pending', 'running');

CREATE TABLE activity (
    id TEXT PRIMARY KEY,

    type TEXT NOT NULL,
    title TEXT NOT NULL DEFAULT '',
    message TEXT NOT NULL DEFAULT '',

    created INTEGER NOT NULL
);

CREATE INDEX idx_activity_created ON activity(created);

CREATE TABLE notifications (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,

    type TEXT NOT NULL,
    title TEXT NOT NULL DEFAULT '',
    message TEXT NOT NULL DEFAULT '',
    data TEXT NOT NULL DEFAULT '{}',

    dedupe_key TEXT NOT NULL,

    read_at INTEGER,
    created INTEGER NOT NULL,
    updated INTEGER NOT NULL
);

CREATE UNIQUE INDEX idx_notifications_user_dedupe
    ON notifications(user_id, dedupe_key);
CREATE INDEX idx_notifications_user_created
    ON notifications(user_id, created DESC);
CREATE INDEX idx_notifications_user_unread
    ON notifications(user_id, read_at);
