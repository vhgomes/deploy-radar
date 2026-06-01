-- schema.sql

CREATE TABLE deployments (
    id              TEXT PRIMARY KEY,
    project_id      TEXT NOT NULL,
    environment_id  TEXT NOT NULL,
    user_id         TEXT NOT NULL,
    status          TEXT NOT NULL,
    started_at      TIMESTAMP,
    finished_at     TIMESTAMP
);
