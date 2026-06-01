-- schema.sql
CREATE INDEX idx_deployments_namespace ON deployments (namespace, name);
CREATE INDEX idx_deployments_status ON deployments (started_at);