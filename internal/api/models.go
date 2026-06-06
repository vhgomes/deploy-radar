package api

import (
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/vhgomes/deploy-radar/internal/repository"
)

type deploymentPayload struct {
	ID                 int32      `json:"id"`
	K8sUID             string     `json:"k8s_uid"`
	Name               string     `json:"name"`
	Namespace          string     `json:"namespace"`
	Image              *string    `json:"image,omitempty"`
	Status             string     `json:"status"`
	StartedAt          *time.Time `json:"started_at,omitempty"`
	CompletedAt        *time.Time `json:"completed_at,omitempty"`
	DurationMs         *int64     `json:"duration_ms,omitempty"`
	ReplicasDesired    *int32     `json:"replicas_desired,omitempty"`
	ReplicasReady      *int32     `json:"replicas_ready,omitempty"`
	ReplicasUpdated    *int32     `json:"replicas_updated,omitempty"`
	K8sResourceVersion *string    `json:"k8s_resource_version,omitempty"`
	ObservedGeneration *int64     `json:"observed_generation,omitempty"`
}

func toDeploymentPayloadFromList(row repository.ListDeploysRow) deploymentPayload {
	return deploymentPayload{
		ID:                 row.ID,
		K8sUID:             row.K8sUid,
		Name:               row.Name,
		Namespace:          row.Namespace,
		Image:              textToString(row.Image),
		Status:             row.Status,
		StartedAt:          timestampToTime(row.StartedAt),
		CompletedAt:        timestampToTime(row.CompletedAt),
		DurationMs:         int8ToPtr(row.DurationMs),
		ReplicasDesired:    int4ToPtr(row.ReplicasDesired),
		ReplicasReady:      int4ToPtr(row.ReplicasReady),
		ReplicasUpdated:    int4ToPtr(row.ReplicasUpdated),
		K8sResourceVersion: textToString(row.K8sResourceVersion),
		ObservedGeneration: int8ToPtr(row.ObservedGeneration),
	}
}

func toDeploymentPayloadFromHistory(row repository.GetDeployByNamespaceRow) deploymentPayload {
	return deploymentPayload{
		ID:                 row.ID,
		K8sUID:             row.K8sUid,
		Name:               row.Name,
		Namespace:          row.Namespace,
		Image:              textToString(row.Image),
		Status:             row.Status,
		StartedAt:          timestampToTime(row.StartedAt),
		CompletedAt:        timestampToTime(row.CompletedAt),
		DurationMs:         int8ToPtr(row.DurationMs),
		ReplicasDesired:    int4ToPtr(row.ReplicasDesired),
		ReplicasReady:      int4ToPtr(row.ReplicasReady),
		ReplicasUpdated:    int4ToPtr(row.ReplicasUpdated),
		K8sResourceVersion: textToString(row.K8sResourceVersion),
		ObservedGeneration: int8ToPtr(row.ObservedGeneration),
	}
}

func textToString(value pgtype.Text) *string {
	if value.Valid {
		return &value.String
	}
	return nil
}

func timestampToTime(value pgtype.Timestamp) *time.Time {
	if value.Valid {
		return &value.Time
	}
	return nil
}

func int4ToPtr(value pgtype.Int4) *int32 {
	if value.Valid {
		return &value.Int32
	}
	return nil
}

func int8ToPtr(value pgtype.Int8) *int64 {
	if value.Valid {
		return &value.Int64
	}
	return nil
}

func parseDateParam(value string) (*time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, nil
	}

	layouts := []string{time.RFC3339, "2006-01-02"}
	for _, layout := range layouts {
		if parsed, err := time.Parse(layout, value); err == nil {
			return &parsed, nil
		}
	}

	return nil, fiber.ErrBadRequest
}
