-- schema.sql

CREATE TABLE deployments (
    id              SERIAL PRIMARY KEY,
    k8s_uid         TEXT UNIQUE NOT NULL,         -- UID do K8s
    name            TEXT NOT NULL,
    namespace       TEXT NOT NULL,
    image           TEXT,
    status          TEXT NOT NULL,                -- rolling, completed, failed
    
    -- Timestamps
    started_at      TIMESTAMP NOT NULL DEFAULT NOW(),
    completed_at    TIMESTAMP,
    updated_at      TIMESTAMP DEFAULT NOW(),
    duration_ms     BIGINT,
    
    -- Replicas
    replicas_desired    INTEGER,
    replicas_ready      INTEGER,
    replicas_updated    INTEGER,
    
    -- Rastreabilidade
    k8s_resource_version TEXT,
    observed_generation BIGINT,
    
    CONSTRAINT unique_deploy UNIQUE(namespace, name, started_at)
);