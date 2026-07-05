# Simple Makefile for deploy-radar

PACKAGE := ./...
GO := go
DB_HOST ?= localhost
DB_PORT ?= 5432
DB_USER ?= $(or $(POSTGRES_USER),postgres)
DB_PASSWORD ?= $(or $(POSTGRES_PASSWORD),postgres)
DB_NAME ?= $(or $(POSTGRES_DB),postgres)
DB_SSL_MODE ?= disable
DB_URL ?= postgresql://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=$(DB_SSL_MODE)

.PHONY: all fmt vet test tidy build clean up start migrate

all: fmt vet test

fmt:
	$(GO) fmt $(PACKAGE)

vet:
	$(GO) vet $(PACKAGE)

test:
	$(GO) test $(PACKAGE)

build:
	$(GO) build $(PACKAGE)

up:
	docker compose up -d postgres

migrate:
	@if [ -f .env ]; then set -a; . ./.env; set +a; fi; \
	DB_HOST="$${DB_HOST:-localhost}"; \
	DB_PORT="$${DB_PORT:-5432}"; \
	DB_USER="$${POSTGRES_USER:-$${DB_USER:-postgres}}"; \
	DB_PASSWORD="$${POSTGRES_PASSWORD:-$${DB_PASSWORD:-postgres}}"; \
	DB_NAME="$${POSTGRES_DB:-$${DB_NAME:-postgres}}"; \
	DB_SSL_MODE="$${DB_SSL_MODE:-disable}"; \
	DB_URL="postgresql://$${DB_USER}:$${DB_PASSWORD}@$${DB_HOST}:$${DB_PORT}/$${DB_NAME}?sslmode=$${DB_SSL_MODE}"; \
	echo "Applying migrations to $${DB_URL}"; \
	psql "$${DB_URL}" -f db/migrations/create_deployments_table.sql; \
	psql "$${DB_URL}" -f db/migrations/create_deployments_idx.sql

start: up
	$(GO) run ./cmd/server

tidy:
	$(GO) mod tidy

clean:
	find . -type f -name '*.test' -delete
