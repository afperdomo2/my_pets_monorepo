# ══════════════════════════════════════════════════════════════════
#  My Pets Monorepo — comandos de desarrollo
#
#  `make` sin argumentos muestra la ayuda (DEFAULT_GOAL := help).
#  Cada target tiene una descripción inline con `##`.
# ══════════════════════════════════════════════════════════════════

.DEFAULT_GOAL := help
SHELL := /bin/sh

API_DIR      := apps/api
BIN_DIR      := bin
BINARY       := $(BIN_DIR)/server
GOBIN        := $(shell go env GOPATH)/bin
AIR          := $(GOBIN)/air
SWAG         := $(GOBIN)/swag
COMPOSE_FILE ?= docker-compose.prod.yml
COMPOSE      = docker compose -f $(COMPOSE_FILE)
TEST_FLAGS   ?= -v

.PHONY: help dev-api build-api test-api test-api-integration lint-api tidy swag clean \
        dev-web build-web lint-web type-check-web \
        docker-dev docker-down docker-logs

##@ General

help: ## Mostrar esta ayuda (target por defecto)
	@awk 'BEGIN { FS = ":.*##"; printf "\nUso: make <target> [VARIABLE=valor]\n" } \
	/^##@/ { printf "\n%s\n", substr($$0, 5) } \
	/^[a-zA-Z0-9_-]+:.*##/ { printf "  %-22s %s\n", $$1, $$2 }' $(MAKEFILE_LIST)
	@printf "\nVariables:\n"
	@printf "  %-22s %s\n" "COMPOSE_FILE" "Compose a usar (actual: $(COMPOSE_FILE))"
	@printf "  %-22s %s\n" "TEST_FLAGS" "Flags extra para go test (actual: $(TEST_FLAGS))"
	@printf "\nEjemplos:\n"
	@printf "  make test-api TEST_FLAGS=\"-run TestLogin -v\"\n"
	@printf "  make docker-dev COMPOSE_FILE=docker-compose.aws.yml\n\n"

##@ Backend (Go)

dev-api: ## Hot-reload del API con air (instala air si falta)
	@test -x $(AIR) || go install github.com/air-verse/air@latest
	@cd $(API_DIR) && $(AIR) -c .air.toml

build-api: ## Compilar el API en bin/server
	@echo "Compilando API..."
	@mkdir -p $(BIN_DIR)
	@cd $(API_DIR) && go build -o "$(CURDIR)/$(BINARY)" ./cmd/server
	@echo "Binario listo en $(BINARY)"

tidy: ## Ordenar dependencias (go mod tidy)
	@cd $(API_DIR) && go mod tidy

swag: ## Regenerar Swagger en apps/api/docs/ (instala swag si falta)
	@test -x $(SWAG) || go install github.com/swaggo/swag/cmd/swag@latest
	@cd $(API_DIR) && $(SWAG) init -g cmd/server/main.go -o docs
	@echo "Swagger regenerado en apps/api/docs/"

##@ Tests y lint

test-api: ## Tests de handlers y unitarios (rápido, sin Docker)
	@cd $(API_DIR) && go test ./... $(TEST_FLAGS)

test-api-integration: ## Tests + repositorio con Postgres real (requiere Docker, ~5 min)
	@docker info >/dev/null 2>&1 || { \
		echo "Error: Docker no está disponible. Iniciá Docker y reintentá."; \
		exit 1; \
	}
	@cd $(API_DIR) && go test -tags=integration ./... $(TEST_FLAGS) -count=1

lint-api: ## Ejecutar go vet
	@cd $(API_DIR) && go vet ./...

##@ Frontend

dev-web: ## Vite dev server en :3000 (requiere pnpm install)
	@pnpm --filter web dev

build-web: ## Build de producción del frontend
	@pnpm --filter web build

lint-web: ## Oxlint + ESLint del frontend
	@pnpm --filter web lint

type-check-web: ## Chequeo de tipos con vue-tsc
	@pnpm --filter web type-check

##@ Docker

docker-dev: ## Levantar Postgres + API + frontend con build (segundo plano)
	@$(COMPOSE) up --build -d
	@echo "Servicios levantados con $(COMPOSE_FILE)"

docker-down: ## Detener y eliminar los contenedores
	@$(COMPOSE) down

docker-logs: ## Seguir logs de los servicios (Ctrl+C para salir)
	@$(COMPOSE) logs -f

##@ Utilidades

clean: ## Eliminar binarios y archivos temporales
	@rm -rf $(BIN_DIR) $(API_DIR)/tmp
	@echo "Binarios y temporales eliminados"
