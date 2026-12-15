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
TF_DIR       := infra/terraform
COMPOSE_FILE ?= docker-compose.prod.yml
COMPOSE      = docker compose -f $(COMPOSE_FILE)
TEST_FLAGS   ?= -v

.PHONY: help dev-api build-api test-api test-api-integration seed-dev lint-api tidy swag clean \
        dev-web build-web lint-web type-check-web test-web \
        docker-dev docker-down docker-logs \
        tf-fmt tf-validate tf-bootstrap-plan tf-bootstrap-apply \
        tf-plan-staging tf-apply-staging tf-destroy-staging \
        tf-plan-prod tf-apply-prod tf-destroy-prod

##@ General

help: ## Mostrar esta ayuda (target por defecto)
	@awk 'BEGIN { FS = ":.*##"; printf "\nUso: make <target> [VARIABLE=valor]\n" } \
	/^##@/ { printf "\n%s\n", substr($$0, 5) } \
	/^[a-zA-Z0-9_-]+:.*##/ { printf "  %-22s %s\n", $$1, $$2 }' $(MAKEFILE_LIST)
	@printf "\nVariables:\n"
	@printf "  %-22s %s\n" "COMPOSE_FILE" "Compose a usar (actual: $(COMPOSE_FILE))"
	@printf "  %-22s %s\n" "TEST_FLAGS" "Flags extra para go test (actual: $(TEST_FLAGS))"
	@printf "  %-22s %s\n" "TF_DIR" "Directorio Terraform (actual: $(TF_DIR))"
	@printf "\nEjemplos:\n"
	@printf "  make test-api TEST_FLAGS=\"-run TestLogin -v\"\n\n"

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

seed-dev: ## Cargar datos falsos en el Postgres de desarrollo (DATABASE_URL)
	@cd $(API_DIR) && go run ./cmd/seed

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

test-web: ## Tests unitarios del frontend (Vitest, lógica pura)
	@pnpm --filter web test

##@ Docker

docker-dev: ## Levantar Postgres + API + frontend con build (segundo plano)
	@$(COMPOSE) up --build -d
	@echo "Servicios levantados con $(COMPOSE_FILE)"

docker-down: ## Detener y eliminar los contenedores
	@$(COMPOSE) down

docker-logs: ## Seguir logs de los servicios (Ctrl+C para salir)
	@$(COMPOSE) logs -f

##@ Terraform (global)

tf-fmt: ## Formatear todos los archivos Terraform
	@terraform -chdir=$(TF_DIR) fmt -recursive

tf-validate: ## Init sin backend + validate de bootstrap, staging y prod
	@for dir in bootstrap/state environments/staging environments/prod; do \
		echo "== $$dir =="; \
		terraform -chdir=$(TF_DIR)/$$dir init -backend=false -input=false >/dev/null; \
		terraform -chdir=$(TF_DIR)/$$dir validate; \
	done

##@ Terraform — bootstrap

tf-bootstrap-plan: ## Plan del bucket de state (requiere credenciales AWS)
	@terraform -chdir=$(TF_DIR)/bootstrap/state init -input=false
	@terraform -chdir=$(TF_DIR)/bootstrap/state plan -input=false -out=tfplan

tf-bootstrap-apply: ## Aplicar el bucket de state (requiere credenciales AWS)
	@terraform -chdir=$(TF_DIR)/bootstrap/state apply -input=false tfplan

##@ Terraform — staging

tf-plan-staging: ## Plan de staging (requiere credenciales AWS)
	@terraform -chdir=$(TF_DIR)/environments/staging init -input=false
	@terraform -chdir=$(TF_DIR)/environments/staging plan -input=false -out=tfplan

tf-apply-staging: ## Aplicar el tfplan guardado de staging
	@test -f $(TF_DIR)/environments/staging/tfplan || { \
		echo "Falta $(TF_DIR)/environments/staging/tfplan. Ejecutá make tf-plan-staging primero."; \
		exit 1; \
	}
	@terraform -chdir=$(TF_DIR)/environments/staging apply -input=false tfplan

tf-destroy-staging: ## Destruir staging (pide confirmación de Terraform)
	@terraform -chdir=$(TF_DIR)/environments/staging destroy

##@ Terraform — prod

tf-plan-prod: ## Plan de prod (requiere credenciales AWS)
	@terraform -chdir=$(TF_DIR)/environments/prod init -input=false
	@terraform -chdir=$(TF_DIR)/environments/prod plan -input=false -out=tfplan

tf-apply-prod: ## Aplicar el tfplan guardado de prod
	@test -f $(TF_DIR)/environments/prod/tfplan || { \
		echo "Falta $(TF_DIR)/environments/prod/tfplan. Ejecutá make tf-plan-prod primero."; \
		exit 1; \
	}
	@terraform -chdir=$(TF_DIR)/environments/prod apply -input=false tfplan

tf-destroy-prod: ## Destruir prod (requiere escribir 'prod' y confirmar)
	@printf "Esto destruye prod. Escribí 'prod' para continuar: "; \
	read answer; \
	[ "$$answer" = "prod" ] || { echo "Cancelado."; exit 1; }
	@terraform -chdir=$(TF_DIR)/environments/prod destroy

##@ Utilidades

clean: ## Eliminar binarios y archivos temporales
	@rm -rf $(BIN_DIR) $(API_DIR)/tmp
	@echo "Binarios y temporales eliminados"
