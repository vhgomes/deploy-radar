-- name: InsertDeploy :exec
INSERT INTO deployments (
    k8s_uid,
    name,
    namespace,
    image,
    status,
    replicas_desired,
    replicas_ready,
    replicas_updated,
    k8s_resource_version,
    observed_generation
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10);

-- name: UpdateDeployStatus :exec
UPDATE deployments
SET status = $1, updated_at = NOW()
WHERE k8s_uid = $2;

-- name: CompleteDeploy :exec
UPDATE deployments
SET 
    status = $1,
    completed_at = $2,
    duration_ms = $3,
    replicas_ready = $4,
    updated_at = NOW()
WHERE k8s_uid = $5;

-- name: UpdateDeployReplicas :exec
UPDATE deployments
SET 
    replicas_ready = $1,
    replicas_updated = $2,
    updated_at = NOW()
WHERE k8s_uid = $3;

-- name: ListDeploys :many
SELECT id, k8s_uid, name, namespace, image, status, started_at, completed_at, 
       duration_ms, replicas_desired, replicas_ready, replicas_updated, 
       k8s_resource_version, observed_generation
FROM deployments
ORDER BY started_at DESC
LIMIT $1 OFFSET $2;

-- name: GetDeployByUID :one
SELECT id, k8s_uid, name, namespace, image, status, started_at, completed_at, 
       duration_ms, replicas_desired, replicas_ready, replicas_updated, 
       k8s_resource_version, observed_generation
FROM deployments
WHERE k8s_uid = $1;

-- name: GetDeployByNamespace :many
SELECT id, k8s_uid, name, namespace, image, status, started_at, completed_at, 
       duration_ms, replicas_desired, replicas_ready, replicas_updated, 
       k8s_resource_version, observed_generation
FROM deployments
WHERE namespace = $1 AND name = $2
ORDER BY started_at DESC
LIMIT $3 OFFSET $4;

-- name: ListDeploysByStatus :many
SELECT id, k8s_uid, name, namespace, image, status, started_at, completed_at, 
       duration_ms, replicas_desired, replicas_ready, replicas_updated, 
       k8s_resource_version, observed_generation
FROM deployments
WHERE status = $1
ORDER BY started_at DESC
LIMIT $2 OFFSET $3;

-- name: GetDeploymentStats :one
SELECT 
    COUNT(*) as total_deploys,
    COUNT(CASE WHEN status = 'completed' THEN 1 END) as successful,
    AVG(EXTRACT(EPOCH FROM (completed_at - started_at)) * 1000)::BIGINT as avg_duration_ms
FROM deployments
WHERE started_at >= $1;
