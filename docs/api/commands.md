# Comandos — Backend Go

Los comandos `make` se ejecutan desde la **raíz del monorepo**. Los comandos `go` se ejecutan desde `apps/api/`.

## Desarrollo

| Comando | Descripción | Docker |
|---|---|---|
| `make` / `make help` | Ayuda por secciones (target por defecto) | ❌ |
| `make dev-api` | Hot-reload con air | ❌ |
| `make build-api` | Compilar binario → `bin/server` | ❌ |
| `make test-api` | Handler + unit tests (~2s) | ❌ |
| `make test-api-integration` | Handler + unit + repo tests (~5 min) | ✅ |
| `make lint-api` | `go vet ./...` | ❌ |
| `make swag` | Regenerar Swagger docs (`apps/api/docs/`) | ❌ |
| `make seed-dev` | Cargar datos falsos en el Postgres local | ❌ |
| `make tidy` | `go mod tidy` | ❌ |
| `make clean` | Eliminar binarios y temporales | ❌ |

## Docker

| Comando | Descripción |
|---|---|
| `make docker-dev` | Levantar Postgres + API + frontend (`docker-compose.prod.yml`) |
| `make docker-down` | Detener y eliminar contenedores |
| `make docker-logs` | Seguir logs de los servicios |

El compose por defecto es `docker-compose.prod.yml`; se puede cambiar con `COMPOSE_FILE`.

## Tests

Ver documentación detallada en [`docs/api/testing.md`](testing.md).

```bash
# Handler + unit (rápido, sin Docker)
make test-api

# Handler + unit + repo (requiere Docker)
make test-api-integration

# Test enfocado en un dominio
go test ./internal/domain/<name>/ -run <TestName> -v

# Test de repositorio (build tag integration)
go test -tags=integration ./internal/domain/<name>/ -run TestGormRepo -v
```

### Test patterns usados

| Tipo | Descripción | Ubicación | Build tag |
|---|---|---|---|---|
| Handler tests | Mocks de repositorios con `testify/mock` + `gin.CreateTestContext` | `internal/domain/<name>/handler_test.go` | — |
| Pure unit tests | Tests sin mocks ni DB (cálculos, validaciones) | `internal/domain/<name>/xxx_test.go` | — |
| Repository tests | Queries reales contra Postgres via testcontainers | `internal/domain/<name>/gorm_repo_test.go` | `integration` |

### Stack de testing

- [`testify`](https://github.com/stretchr/testify) — mocks (`testify/mock`) y aserciones (`testify/require`)
- `httptest` — `ResponseRecorder` + `gin.CreateTestContext`
- Sin DB en tests de handlers (repositorios mockeados)
- [`testcontainers-go`](https://golang.testcontainers.org/) — Postgres 16 en contenedor para tests de repositorio
- Los tests de repositorio se excluyen por defecto con `//go:build integration`; se ejecutan con `-tags=integration`

## Swagger / Documentación de endpoints

- Cada vez que se **cree, modifique o elimine un endpoint**, ejecutar `make swag` para regenerar los docs.
- Los handlers usan anotaciones `// @Summary`, `// @Param`, `// @Success`, `// @Router` (ver ejemplos en los handlers existentes).
- Los archivos generados están en `apps/api/docs/` (`docs.go`, `swagger.json`, `swagger.yaml`).

## Build con restricciones de red

```bash
GONOSUMDB="*" go build ./...
```
