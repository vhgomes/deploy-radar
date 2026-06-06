package api

import (
	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vhgomes/deploy-radar/internal/repository"
	"k8s.io/client-go/kubernetes"
)

type Handler struct {
	repo       repository.ExtendedQuerier
	pool       *pgxpool.Pool
	kubeClient *kubernetes.Clientset
}

func NewHandler(repo repository.ExtendedQuerier, pool *pgxpool.Pool, kubeClient *kubernetes.Clientset) *Handler {
	return &Handler{repo: repo, pool: pool, kubeClient: kubeClient}
}

func RegisterRoutes(app *fiber.App, h *Handler) {
	app.Get("/health", h.Health)
	app.Get("/ready", h.Ready)
	app.Get("/deployments", h.ListDeployments)
	app.Get("/deployments/:name/history", h.GetDeploymentHistory)
	app.Get("/stats/summary", h.GetStatsSummary)
}
