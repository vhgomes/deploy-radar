-- name: InsertDeploy
INSERT INTO deployments (
    id,
    project_id,
    environment_id,
    user_id,
    status,
    started_at,
    finished_at
) VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: CompleteDeploy
UPDATE deployments
SET status = $1, finished_at = $2
WHERE id = $3;

-- name: ListDeploys
SELECT id, project_id, environment_id, user_id, status, started_at, finished_at from deployments
ORDER BY started_at DESC
LIMIT $3 OFFSET $4;

-- name: GetDeployByID
SELECT id, project_id, environment_id, user_id, status, started_at, finished_at from deployments
WHERE id = $1;

-- name: ListDeployHistory
SELECT id, project_id, environment_id, user_id, status, started_at, finished_at from deployments
WHERE project_id = $1 AND environment_id = $2 order by started_at DESC
LIMIT $3 OFFSET $4;
