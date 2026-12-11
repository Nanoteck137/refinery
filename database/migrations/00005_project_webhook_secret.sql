-- NOTE(patrik): Final

ALTER TABLE projects ADD COLUMN webhook_secret TEXT NOT NULL DEFAULT '';

UPDATE projects
SET webhook_secret = lower(hex(randomblob(32)))
WHERE webhook_secret = '';
