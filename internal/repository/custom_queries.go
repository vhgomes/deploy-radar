package repository

import (
	"context"
	"fmt"
	"time"
)

const deploymentsBaseColumns = `id, k8s_uid, name, namespace, image, status, started_at, completed_at, duration_ms, replicas_desired, replicas_ready, replicas_updated, k8s_resource_version, observed_generation`

type ExtendedQuerier interface {
	Querier
	ListDeploysFiltered(ctx context.Context, namespace, status string, from, to *time.Time, limit, offset int32) ([]ListDeploysRow, error)
	GetDeploymentHistoryByName(ctx context.Context, name, namespace string, limit, offset int32) ([]GetDeployByNamespaceRow, error)
	GetDeploymentStatsSince(ctx context.Context, since time.Time) (GetDeploymentStatsRow, error)
}

func (q *Queries) ListDeploysFiltered(ctx context.Context, namespace, status string, from, to *time.Time, limit, offset int32) ([]ListDeploysRow, error) {
	query := fmt.Sprintf(`SELECT %s FROM deployments WHERE 1=1`, deploymentsBaseColumns)
	args := make([]interface{}, 0, 6)

	if namespace != "" {
		args = append(args, namespace)
		query += fmt.Sprintf(" AND namespace = $%d", len(args))
	}

	if status != "" {
		args = append(args, status)
		query += fmt.Sprintf(" AND status = $%d", len(args))
	}

	if from != nil {
		args = append(args, *from)
		query += fmt.Sprintf(" AND started_at >= $%d", len(args))
	}

	if to != nil {
		args = append(args, *to)
		query += fmt.Sprintf(" AND started_at <= $%d", len(args))
	}

	args = append(args, limit, offset)
	query += fmt.Sprintf(" ORDER BY started_at DESC LIMIT $%d OFFSET $%d", len(args)-1, len(args))

	rows, err := q.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []ListDeploysRow
	for rows.Next() {
		var row ListDeploysRow
		if err := rows.Scan(
			&row.ID,
			&row.K8sUid,
			&row.Name,
			&row.Namespace,
			&row.Image,
			&row.Status,
			&row.StartedAt,
			&row.CompletedAt,
			&row.DurationMs,
			&row.ReplicasDesired,
			&row.ReplicasReady,
			&row.ReplicasUpdated,
			&row.K8sResourceVersion,
			&row.ObservedGeneration,
		); err != nil {
			return nil, err
		}
		items = append(items, row)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return items, nil
}

func (q *Queries) GetDeploymentHistoryByName(ctx context.Context, name, namespace string, limit, offset int32) ([]GetDeployByNamespaceRow, error) {
	query := fmt.Sprintf(`SELECT %s FROM deployments WHERE name = $1`, deploymentsBaseColumns)
	args := make([]interface{}, 0, 4)
	args = append(args, name)

	if namespace != "" {
		args = append(args, namespace)
		query += fmt.Sprintf(" AND namespace = $%d", len(args))
	}

	args = append(args, limit, offset)
	query += fmt.Sprintf(" ORDER BY started_at DESC LIMIT $%d OFFSET $%d", len(args)-1, len(args))

	rows, err := q.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []GetDeployByNamespaceRow
	for rows.Next() {
		var row GetDeployByNamespaceRow
		if err := rows.Scan(
			&row.ID,
			&row.K8sUid,
			&row.Name,
			&row.Namespace,
			&row.Image,
			&row.Status,
			&row.StartedAt,
			&row.CompletedAt,
			&row.DurationMs,
			&row.ReplicasDesired,
			&row.ReplicasReady,
			&row.ReplicasUpdated,
			&row.K8sResourceVersion,
			&row.ObservedGeneration,
		); err != nil {
			return nil, err
		}
		items = append(items, row)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return items, nil
}

func (q *Queries) GetDeploymentStatsSince(ctx context.Context, since time.Time) (GetDeploymentStatsRow, error) {
	query := `SELECT COUNT(*) as total_deploys, COUNT(CASE WHEN status = 'completed' THEN 1 END) as successful, COALESCE(AVG(EXTRACT(EPOCH FROM (completed_at - started_at)) * 1000)::BIGINT, 0) as avg_duration_ms FROM deployments WHERE started_at >= $1`
	row := q.db.QueryRow(ctx, query, since)
	var stats GetDeploymentStatsRow
	if err := row.Scan(&stats.TotalDeploys, &stats.Successful, &stats.AvgDurationMs); err != nil {
		return GetDeploymentStatsRow{}, err
	}
	return stats, nil
}
