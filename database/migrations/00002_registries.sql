-- NOTE(patrik): Final

CREATE TABLE registries (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL UNIQUE CHECK(name<>''),
    base_path TEXT NOT NULL UNIQUE CHECK(base_path<>''),

    username TEXT NOT NULL DEFAULT '',
    password TEXT NOT NULL DEFAULT '',

    created INTEGER NOT NULL,
    updated INTEGER NOT NULL
);
