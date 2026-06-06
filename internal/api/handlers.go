package api

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
)

func (h *Handler) Health(c *fiber.Ctx) error {
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"status": "ok"})
}

func (h *Handler) Ready(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := h.pool.Ping(ctx); err != nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
			"status": "unavailable",
			"reason": "database",
			"error":  err.Error(),
		})
	}

	if h.kubeClient == nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
			"status": "unavailable",
			"reason": "kubernetes",
			"error":  "Kubernetes client is not configured",
		})
	}

	if _, err := h.kubeClient.Discovery().ServerVersion(); err != nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
			"status": "unavailable",
			"reason": "kubernetes",
			"error":  err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{"status": "Ready"})
}

func (h *Handler) ListDeployments(c *fiber.Ctx) error {
	namespace := strings.TrimSpace(c.Query("namespace", ""))
	status := strings.TrimSpace(c.Query("status", ""))
	from, err := parseDateParam(c.Query("from", ""))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid from date"})
	}
	to, err := parseDateParam(c.Query("to", ""))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid to date"})
	}

	page, limit := parsePaging(c)
	offset := int32((page - 1) * limit)

	items, err := h.repo.ListDeploysFiltered(c.Context(), namespace, status, from, to, int32(limit), offset)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	payloads := make([]deploymentPayload, 0, len(items))
	for _, row := range items {
		payloads = append(payloads, toDeploymentPayloadFromList(row))
	}

	return c.JSON(fiber.Map{
		"page":  page,
		"limit": limit,
		"items": payloads,
	})
}

func (h *Handler) GetDeploymentHistory(c *fiber.Ctx) error {
	name := strings.TrimSpace(c.Params("name"))
	if name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Deployment name is required"})
	}

	namespace := strings.TrimSpace(c.Query("namespace", ""))
	page, limit := parsePaging(c)
	offset := int32((page - 1) * limit)

	rows, err := h.repo.GetDeploymentHistoryByName(c.Context(), name, namespace, int32(limit), offset)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	payloads := make([]deploymentPayload, 0, len(rows))
	for _, row := range rows {
		payloads = append(payloads, toDeploymentPayloadFromHistory(row))
	}

	return c.JSON(fiber.Map{
		"page":      page,
		"limit":     limit,
		"namespace": namespace,
		"items":     payloads,
	})
}

func (h *Handler) GetStatsSummary(c *fiber.Ctx) error {
	from, err := parseDateParam(c.Query("from", ""))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid from date"})
	}
	if from == nil {
		defaultFrom := time.Now().AddDate(0, 0, -30)
		from = &defaultFrom
	}

	stats, err := h.repo.GetDeploymentStatsSince(c.Context(), *from)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{
		"from":            from.Format(time.RFC3339),
		"total_deploys":   stats.TotalDeploys,
		"successful":      stats.Successful,
		"avg_duration_ms": stats.AvgDurationMs,
	})
}

func parsePaging(c *fiber.Ctx) (page int, limit int) {
	page = 1
	limit = 20

	pageValue := strings.TrimSpace(c.Query("page", "1"))
	if parsed, err := strconv.Atoi(pageValue); err == nil && parsed > 0 {
		page = parsed
	}

	limitValue := strings.TrimSpace(c.Query("limit", "20"))
	if parsed, err := strconv.Atoi(limitValue); err == nil && parsed > 0 {
		limit = parsed
	}

	return page, limit
}
