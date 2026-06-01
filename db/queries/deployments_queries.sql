-- name: InsertDeploy :exec
INSERT INTO deployments (
    id,
    project_id,
    environment_id,
    user_id,
    status,
    started_at,
    finished_at
)
VALUES ($1::text, $2::text, $3::text, $4::text, $5::text, $6::timestamp, $7::timestamp);

-- name: CompleteDeploy :exec
UPDATE deployments
SET status = $1::text, finished_at = $2::timestamp
WHERE id = $3::text;

-- name: ListDeploys :many
SELECT id, project_id, environment_id, user_id, status, started_at, finished_at
FROM deployments
ORDER BY started_at DESC
LIMIT $1::int OFFSET $2::int;

-- name: GetDeployByID :one
SELECT id, project_id, environment_id, user_id, status, started_at, finished_at from deployments
WHERE id = $1::text;

-- name: ListDeployHistory :many
SELECT id, project_id, environment_id, user_id, status, started_at, finished_at from deployments
WHERE project_id = $1::text AND environment_id = $2::text order by started_at DESC
LIMIT $3::int OFFSET $4::int;
