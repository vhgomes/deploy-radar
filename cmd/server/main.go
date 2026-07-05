package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vhgomes/deploy-radar/internal/api"
	"github.com/vhgomes/deploy-radar/internal/repository"
	"github.com/vhgomes/deploy-radar/pkg"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	config, err := pkg.LoadConfig()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load config: %v\n", err)
		os.Exit(1)
	}

	pool, err := pgxpool.New(ctx, buildDatabaseURL(config))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to connect to postgres: %v\n", err)
		os.Exit(1)
	}
	defer pool.Close()

	kubeClient, err := buildKubeClient()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: failed to build kube config: %v\n", err)
	}

	handler := api.NewHandler(repository.New(pool), pool, kubeClient)

	app := fiber.New(fiber.Config{})
	app.Use(logger.New(logger.Config{
		Format: "${time} ${status} ${method} ${path} ${latency}\n",
	}))
	app.Use(recover.New())

	api.RegisterRoutes(app, handler)

	port := config.ServerPort
	if port == "" {
		port = "8080"
	}

	if err := app.Listen(":" + port); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to start server: %v\n", err)
		os.Exit(1)
	}
}

func buildDatabaseURL(cfg *pkg.Config) string {
	if cfg.DatabaseURL != "" {
		return cfg.DatabaseURL
	}

	sslmode := cfg.DBSSLMode
	if sslmode == "" {
		sslmode = "disable"
	}

	if cfg.DBHost == "" {
		cfg.DBHost = "localhost"
	}
	if cfg.DBPort == "" {
		cfg.DBPort = "5432"
	}

	return fmt.Sprintf("postgresql://%s:%s@%s:%s/%s?sslmode=%s",
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBName,
		sslmode,
	)
}

func buildKubeClient() (*kubernetes.Clientset, error) {
	cfg, err := buildKubeConfig()
	if err != nil {
		return nil, err
	}
	if cfg == nil {
		return nil, nil
	}

	clientset, err := kubernetes.NewForConfig(cfg)
	if err != nil {
		return nil, err
	}

	return clientset, nil
}

func buildKubeConfig() (*rest.Config, error) {
	kubeconfig := os.Getenv("KUBECONFIG")
	if kubeconfig != "" {
		if _, err := os.Stat(kubeconfig); err == nil {
			cfg, err := clientcmd.BuildConfigFromFlags("", kubeconfig)
			if err == nil {
				return cfg, nil
			}
		}
	}

	if kubeconfig == "" {
		homeDir, err := os.UserHomeDir()
		if err == nil {
			defaultPath := filepath.Join(homeDir, ".kube", "config")
			if _, err := os.Stat(defaultPath); err == nil {
				cfg, err := clientcmd.BuildConfigFromFlags("", defaultPath)
				if err == nil {
					return cfg, nil
				}
			}
		}
	}

	cfg, err := rest.InClusterConfig()
	if err != nil {
		return nil, nil
	}
	return cfg, nil
}
