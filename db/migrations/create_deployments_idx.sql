-- schema.sql
CREATE INDEX idx_deployments_project_env ON deployments (project_id, environment_id);
CREATE INDEX idx_deployments_started_at ON deployments (started_at);