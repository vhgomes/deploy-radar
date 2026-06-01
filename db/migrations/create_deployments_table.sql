-- schema.sql

CREATE TABLE deployments (
    id              UUID PRIMARY KEY,
    name            TEXT NOT NULL,
    namespace       TEXT NOT NULL,
    image           TEXT NOT NULL,
    status          TEXT NOT NULL,
    started_at      TIMESTAMP,
    completed_at    TIMESTAMP,
    duration_ms     INTEGER,
    replicas_desired INTEGER,
    replicas_ready  INTEGER
);
