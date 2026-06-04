CREATE INDEX idx_namespace_name ON deployments(namespace, name);
CREATE INDEX idx_started_at ON deployments(started_at DESC);
CREATE INDEX idx_status ON deployments(status);