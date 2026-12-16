# AGENTS.md

Guía compacta para agentes en este monorepo. Detalles por tema en `docs/`.

## Stack

| Capa | Tecnología |
|---|---|
| Backend | Go 1.25 + Gin + GORM |
| Frontend | Vue 3 + Vite 7 + TypeScript + TanStack Query |
| Monorepo | pnpm workspaces + Turborepo |
| Base de datos | Postgres 16 |
| Contenedores | Docker Compose (3 servicios: `db`, `api`, `web`) |

## Skills disponibles (`.agents/skills/`)

Cargar con `skill` tool según la tarea. `.agents/` está ignorado por git; tras clonar, restaurar con `npx skills install` (el listado versionado está en `skills-lock.json`).

| Skill | Cuándo usarlo |
|---|---|
| `vue` | Componentes SFC, Composition API, macros, reactividad |
| `vue-best-practices` | **Obligatorio** para cualquier tarea Vue |
| `vue-router-best-practices` | Rutas, navigation guards, params, ciclo de vida de componentes de ruta |
| `vue-debug-guides` | Debugging runtime/SSR/hidratación Vue |
| `vue-pinia-best-practices` | Stores Pinia, estado global |
| `vite` | Configuración Vite, plugins, SSR, Rolldown |
| `tanstack-vue-query-skilld` | `@tanstack/vue-query`: queries, caché, mutations, invalidación |
| `zod` | Schemas Zod, validación, tipos inferidos |
| `turborepo` | Pipeline tasks, turbo.json, caché, filtros |
| `pnpm` | Workspaces, catálogo, overrides, filtros pnpm |
| `typescript-advanced-types` | Tipos complejos, genéricos, condicionales |
| `frontend-design` | UI/UX, componentes visuales, diseño |
| `accessibility` | Auditoría a11y WCAG 2.2 |
| `golang-code-style` | Estilo y claridad en código Go |
| `golang-project-layout` | Estructura `cmd/internal`, paquetes y módulos |
| `golang-error-handling` | Wrapping, `errors.Is/As`, logging con slog |
| `golang-security` | Auth, cookies, input, secretos, gosec |
| `golang-testing` | Table-driven tests, integración, cobertura |
| `golang-stretchr-testify` | `testify` assert/require/mock/suite |
| `golang-lint` | `go vet`, golangci-lint, `nolint` |
| `gorm-development` | Modelos, migraciones, CRUD, asociaciones GORM |

## Context7 MCP — documentación de librerías

Usar **siempre** para librerías nuevas o dudas de API:

1. `context7_resolve-library-id` con nombre exacto
2. `context7_query-docs` con el ID y la pregunta

## Comandos

### Backend (raíz, vía Makefile)

| Comando | Descripción | Docker |
|---|---|---|
| `make` / `make help` | Ayuda por secciones (target por defecto) | ❌ |
| `make dev-api` | Hot-reload con air | ❌ |
| `make test-api` | Tests handler + unit (~2s) | ❌ |
| `make test-api-integration` | Handler + unit + repo (~5 min) | ✅ |
| `make lint-api` | `go vet ./...` | ❌ |
| `make swag` | Regenerar Swagger docs | ❌ |
| `make tidy` | `go mod tidy` | ❌ |
| `make build-api` | Compilar binario `bin/server` | ❌ |
| `make clean` | Eliminar binarios y temporales | ❌ |
| `make docker-dev` | Postgres + API + frontend | ✅ |
| `make docker-down` | Detener contenedores | ✅ |
| `make docker-logs` | Seguir logs | ✅ |

### Frontend (desde `apps/web/`)

| Comando | Descripción |
|---|---|
| `pnpm dev` | Vite dev server `:3000` (proxy `/api/*` → `:8080`) |
| `pnpm type-check` | `vue-tsc --build` (**obligatorio** tras cambios `.ts`/`.vue`) |
| `pnpm test` | Vitest (lógica pura, entorno node sin jsdom) |
| `pnpm lint` | `run-s lint:*` (oxlint primero, eslint después) |
| `pnpm build` | `run-p type-check "build-only"` |

Atajos desde la raíz (Makefile): `make dev-web`, `make build-web`, `make lint-web`,
`make type-check-web` y `make test-web` (delegan en `pnpm --filter web`).

### Raíz

| Comando | Descripción |
|---|---|
| `pnpm dev` | Turborepo dev (frontend) |
| `pnpm build` | Turborepo build |
| `pnpm lint` | Turborepo lint |

### Terraform (raíz, vía Makefile)

| Comando | Descripción |
|---|---|
| `make tf-fmt` | Formatear Terraform |
| `make tf-validate` | `init -backend=false` + `validate` de bootstrap, staging y prod |
| `make tf-bootstrap-plan` | Plan del bucket de state (una vez) |
| `make tf-bootstrap-apply` | Aplicar el bucket de state (una vez) |
| `make tf-plan-staging` | Plan de staging (credenciales AWS) |
| `make tf-apply-staging` | Aplicar el `tfplan` guardado de staging |
| `make tf-destroy-staging` | Destruir staging (pide confirmación) |
| `make tf-plan-prod` | Plan de prod (credenciales AWS) |
| `make tf-apply-prod` | Aplicar el `tfplan` guardado de prod |
| `make tf-destroy-prod` | Destruir prod (requiere escribir `prod`) |

State remoto: bucket dedicado `afperdomo-my-pets-tfstate`, keys `<env>/terraform.tfstate`, con
`use_lockfile`. Los `terraform.tfvars` reales están ignorados; se versionan los `.example`.

> **No ejecutar** `tf-apply-*`, `tf-destroy-*` ni `tf-bootstrap-apply` sin permiso explícito del
> usuario. Se permite `fmt`, `init`, `validate`, `plan`, `show` y `output`.

## Reglas

- **No commits automáticos** — solo cuando el usuario lo pida
- **Terraform apply/destroy**: no ejecutar `terraform apply`, `terraform destroy`, `terraform import` ni los targets `tf-apply-*`, `tf-destroy-*`, `tf-bootstrap-apply` sin permiso explícito del usuario. Se permite `fmt`, `init`, `validate`, `plan`, `show`, `output` y `make tf-validate` / `make tf-plan-*`. Para crear o destruir recursos, pedir confirmación al usuario o darle los comandos para que los ejecute él.
- **Ramas**: `develop` es la rama por defecto; los PR de trabajo van a `develop`. `main` solo recibe PR desde `develop`; no hacer push directo a ninguna de las dos.
- **Dependabot**: solo alertas; no hay PRs ni ramas automáticas. Corregir dependencias en una rama normal con PR a `develop`.
- **Documentación en español** — comentarios, docstrings, commits
- **Type-check obligatorio** tras cambios en `.ts`/`.vue` (no confiar solo en linter)
- **Swagger**: `make swag` tras crear/modificar/eliminar endpoints
- **GORM AutoMigrate** corre al iniciar (`internal/database/`)
- **authStore.initSession()** se ejecuta **antes** de `app.mount()` en `main.ts`
- Leer `docs/rules.md` — enums (const objects, no TS `enum`), paginación, lint
- Leer `docs/web/pitfalls.md` — doble request al refrescar listas, servicios sin HTTP compartido
- **Nuevas librerías**: seguir checklist en `docs/library-vetting.md` (reputación, bundle, licencia, Context7)

## Arquitectura

| Ruta | Contenido |
|---|---|
| `apps/api/cmd/server/main.go` | Entrypoint backend |
| `apps/api/internal/domain/<name>/` | Cada dominio: handler, repository (interface + GORM), payload, routes |
| `apps/api/internal/server/server.go` | Cableado: crea repos, instancia handlers, registra rutas |
| `apps/web/src/main.ts` | Entrypoint frontend |
| `apps/web/src/composables/` | TanStack Query hooks (CRUD + cache) |
| `apps/web/src/services/` | Llamadas HTTP (`get/post/put/patch/del` desde `@/services/http`) |
| `apps/web/src/schemas/` | Zod schemas para formularios (vee-validate) |
| `apps/web/src/stores/` | Pinia (sesión, UI) |
| `infra/terraform/environments/<env>/` | Root module Terraform por entorno |
| `infra/terraform/modules/` | Módulos reutilizables (network, ecr, rds, ecs, alb, iam) |

**Excepciones HTTP**: `healthCatalogService` y `setupService` tienen su propio `request()`, no usan `@/services/http`.

## Pre-commit hooks (Lefthook)

| Job | Se ejecuta si cambian |
|---|---|
| `lint-api` | `apps/api/**/*.go` |
| `test-api` | `apps/api/**/*.go` |
| `test-api-integration` | `apps/api/**/gorm_repo.go` |
| `lint-web` | `apps/web/**/*.{ts,vue}` |
| `type-check` | `apps/web/**/*.{ts,vue}` |
| `lint-terraform` | `infra/terraform/**/*.{tf,tfvars}` |
| `commit-msg` | todos los commits (valida Conventional Commits) |

Los repo tests solo se ejecutan si cambió algún `gorm_repo.go`. Config: `lefthook.yml`.

## Testing

### Backend (Go)

| Tipo | Stack | Archivo | Build tag |
|---|---|---|---|
| Handler | `testify/mock` + `gin.CreateTestContext` | `handler_test.go` | — |
| Pure unit | `testing` + `testify/require` | `*_test.go` | — |
| Repository | `testcontainers-go` + Postgres 16 | `gorm_repo_test.go` | `integration` |

- Sin DB en handler tests (repos mockeados via interfaces)
- Repo tests levantan Postgres real en Docker, solo con `-tags=integration`
- Tras cambios backend: `make test-api` → `make lint-api`
- Repo tests solo bajo pedido explícito o antes de mergear
- Actualizar tabla de cobertura en `docs/api/testing.md` al crear/modificar tests
- Seed de datos: UUIDs con helper `uid(n)`, fechas con `time.Now().UTC()`

### Frontend

Vitest configurado para lógica pura (`pnpm --filter web test`); tests colocalizados en
`apps/web/src/utils/*.test.ts` (entorno `node`, sin jsdom).

## Docker Compose

| Archivo | Incluye DB | Uso |
|---|---|---|
| `docker-compose.prod.yml` | ✅ Postgres interno | Producción local, build multi-stage |

## Convenciones clave

- **Enums**: `const` objects, NO TypeScript `enum`
- **Auth**: Cookies HttpOnly (`access_token` 20 min, `refresh_token` 20 días), no localStorage
- **Contratos FE/BE**: tipos TypeScript deben reflejar exactamente structs Go
- **Redes restringidas**: `GONOSUMDB="*" go build ./...` si hay problemas

## Datos de prueba

`make seed-dev` crea datos falsos (mascotas, peso, medicamentos, rutina, gastos y citas) en el
Postgres local de Docker usando `DATABASE_URL` de `apps/api/.env`. Usuario demo:
`demo@mypets.local` / `Password123!` (configurable con `SEED_EMAIL`).
