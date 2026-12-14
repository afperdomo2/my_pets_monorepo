# 🐾 My Pets Monorepo

> Gestión de mascotas — API REST con Go + Gin y frontend Vue 3 + TypeScript.

---

## 📁 Estructura

```
my_pets_monorepo/
├── apps/
│   ├── api/                 # Backend — Go 1.25 + Gin + GORM
│   │   ├── cmd/server/      # Entrypoint
│   │   ├── internal/        # Config, dominios, middleware, server
│   │   └── docs/            # Swagger generado
│   └── web/                 # Frontend — Vue 3 + Vite 7 + TS
├── .github/workflows/       # CI, branch guard y deploy a ECR
├── .github/ISSUE_TEMPLATE/  # Plantillas de bug y propuesta
├── CONTRIBUTING.md          # Guía de contribución
├── RUNBOOK.md               # Operación, deploy e incidentes
├── docs/
│   ├── api/                 # Comandos, convenciones y testing backend
│   ├── web/                 # Comandos, convenciones y pitfalls frontend
│   ├── diagrams/            # Arquitectura y flujo de ramas (HTML + PNG)
│   ├── github/              # Flujo de ramas, checks y plantillas
│   ├── adr/                 # Decisiones de arquitectura y proceso
│   ├── architecture.md      # Arquitectura detallada
│   ├── library-vetting.md   # Checklist para nuevas librerías
│   └── rules.md             # Reglas del proyecto
├── scripts/                 # build-and-push.sh
├── AGENTS.md                # Guía para agentes IA
├── docker-compose.prod.yml  # Producción local (build multi-stage)
├── docker-compose.aws.yml   # AWS EC2 (imágenes desde ECR)
├── lefthook.yml             # Pre-commit hooks
├── Makefile                 # Comandos de backend y Docker
├── .env.example             # Variables de entorno
├── pnpm-workspace.yaml      # Workspaces pnpm
└── turbo.json               # Turborepo config
```

---

## ⚙️ Requisitos

| Herramienta | Versión mínima |
|---|---|
| Go | 1.25+ |
| Node.js | 22+ |
| pnpm | 10+ |
| Docker + Compose | Cualquier versión reciente (stack local, tests de integración y producción) |

---

## 🧭 Arquitectura

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/diagrams/architecture-dark.png">
  <img src="docs/diagrams/architecture.png" alt="Arquitectura: usuario → nginx/Vue 3 → API Go/Gin → PostgreSQL dentro de Docker Compose; Google OAuth y Swagger como integraciones.">
</picture>

En desarrollo, Vite sirve el frontend en `:3000` y hace proxy de `/api/*` a la API en `:8080`. En producción, nginx sirve la SPA y hace proxy de `/api/` al servicio `api:8080`; PostgreSQL queda en la red interna de Docker Compose.

El HTML autocontenido en [`docs/diagrams/architecture.html`](docs/diagrams/architecture.html) es la fuente editable del diagrama.

---

## 🚀 Desarrollo local

```bash
# 1. Instalar dependencias JS (también instala los hooks de lefthook)
pnpm install

# 2. Backend con hot-reload (air se instala solo si falta)
#    Requiere PostgreSQL en localhost:5432 (o usá make docker-dev)
#    Opcional: cp apps/api/.env.example apps/api/.env para OAuth/JWT
make dev-api

# 3. Frontend (otra terminal)
pnpm dev
```

> El frontend corre en `:3000` y hace proxy de `/api/*` → `:8080` automáticamente vía Vite.
>
> ¿Solo querés levantar todo el stack? Copiá `.env.example` a `.env` y usá `make docker-dev` (build + Postgres + API + frontend en contenedores).

---

## 🚢 Producción con Docker

### 🖥️ Local (PostgreSQL en contenedor)

```bash
# 1. Configurar variables de entorno
cp .env.example .env

# 2. Editar las variables obligatorias en .env
```

| Variable | Descripción | Ejemplo |
|---|---|---|
| `POSTGRES_PASSWORD` | Contraseña de PostgreSQL | `change-this-password-in-production` |
| `JWT_SECRET` | Secreto para firmar tokens JWT | `change-this-to-a-random-secret-in-production` |
| `APP_URL` | URL pública de la API (usada por OAuth) | `http://localhost:8080` |
| `FRONTEND_URL` | URL pública del frontend | `http://localhost:3000` |

> `DATABASE_URL` la construye `docker-compose.prod.yml` a partir de `POSTGRES_PASSWORD` y del servicio `db`; no hace falta definirla en `.env`.
>
> `GOOGLE_CLIENT_ID` y `GOOGLE_CLIENT_SECRET` son opcionales (solo se necesitan para OAuth).

```bash
# 3. Build y despliegue
docker compose -f docker-compose.prod.yml up --build -d

# 4. Detener servicios
docker compose -f docker-compose.prod.yml down
```

---

## ☁️ AWS EC2 con ECR

Deploy en un EC2 usando imágenes pre-construidas desde Amazon ECR.
**No se compila en el servidor** — se evita el OOM por RAM limitada (t3.micro).

### 📋 Prerrequisitos

| Recurso | Descripción |
|---|---|
| Repos ECR | `my-pets-api` y `my-pets-web` creados en AWS |
| GitHub Secrets | `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, `AWS_REGION` |
| EC2 | Docker instalado y autenticado contra ECR |

**Ruta:** Settings → Secrets and variables → Actions → Repository secrets (la pestaña por defecto, no "Environment secrets").

```bash
# Crear repos en ECR (una vez)
aws ecr create-repository --repository-name my-pets-api
aws ecr create-repository --repository-name my-pets-web
```

### 🏗️ Build & push manual

Desde tu máquina local (no en EC2):

```bash
export AWS_ACCOUNT_ID=123456789012
export AWS_REGION=us-east-1
export IMAGE_TAG=$(git rev-parse --short HEAD)

bash scripts/build-and-push.sh
```

Esto construye las imágenes, las tagea con el SHA del commit + `latest`, y las sube a ECR.

### 🤖 CI/CD automático

El workflow [`deploy-ecr.yml`](.github/workflows/deploy-ecr.yml) se activa al pushear a `main` cuando hay cambios en `apps/api/`, `apps/web/`, `pnpm-lock.yaml` o `pnpm-workspace.yaml`.

Build + push automáticos sin intervención manual.

### 🚀 Deploy en EC2

```bash
# 1. Configurar variables
cp .env.example .env
# Editar POSTGRES_PASSWORD, JWT_SECRET, APP_URL, FRONTEND_URL
# y AWS_ACCOUNT_ID, AWS_REGION
# APP_URL=http://<ip-publica-ec2>
# FRONTEND_URL=http://<ip-publica-ec2>

# 2. Cargar variables y autenticar contra ECR
set -a; . ./.env; set +a
aws ecr get-login-password --region "$AWS_REGION" \
  | docker login --username AWS --password-stdin \
      "$AWS_ACCOUNT_ID.dkr.ecr.$AWS_REGION.amazonaws.com"

# 3. Descargar última versión y levantar
docker compose -f docker-compose.aws.yml pull
docker compose -f docker-compose.aws.yml up -d
```

### ⏪ Rollback

Si una versión falla, volvés al SHA anterior:

```bash
IMAGE_TAG=sha-anterior docker compose -f docker-compose.aws.yml pull
IMAGE_TAG=sha-anterior docker compose -f docker-compose.aws.yml up -d
```

### 📦 Servicios

| Servicio | Imagen | Expuesto |
|---|---|---|
| `db` | `postgres:16-alpine` (Docker Hub) | Solo red interna |
| `api` | ECR `my-pets-api` | Solo red interna |
| `web` | ECR `my-pets-web` | Puerto `80` en el host |

---

## 🔨 Comandos disponibles

### 🖥️ Backend (desde raíz, vía Makefile)

Ejecutar `make` sin argumentos muestra la ayuda agrupada por secciones.

| Comando | Descripción | Docker |
|---|---|---|
| `make` / `make help` | Mostrar ayuda por secciones (target por defecto) | ❌ |
| `make dev-api` | Hot-reload con air (local) | ❌ |
| `make build-api` | Compilar binario `bin/server` | ❌ |
| `make test-api` | Tests handler + unit (~2s) | ❌ |
| `make test-api-integration` | Tests handler + unit + repo (~5 min) | ✅ |
| `make lint-api` | `go vet ./...` | ❌ |
| `make tidy` | `go mod tidy` | ❌ |
| `make swag` | Regenerar Swagger docs | ❌ |
| `make clean` | Eliminar binarios y temporales | ❌ |

Ver detalle en [`docs/api/commands.md`](docs/api/commands.md).

### 🐳 Docker (desde raíz, vía Makefile)

| Comando | Descripción |
|---|---|
| `make docker-dev` | Levantar `db` + `api` + `web` con build (`docker-compose.prod.yml`) |
| `make docker-down` | Detener y eliminar los contenedores |
| `make docker-logs` | Seguir logs de los servicios |

Se puede usar otro compose con `COMPOSE_FILE`, por ejemplo:
`make docker-dev COMPOSE_FILE=docker-compose.aws.yml`.

### 🌐 Frontend (desde `apps/web/`)

| Comando | Descripción |
|---|---|
| `pnpm dev` | Vite dev server `:3000` |
| `pnpm build` | Build producción |
| `pnpm lint` | Oxlint + ESLint |
| `pnpm type-check` | `vue-tsc --build` |

También disponible desde la raíz vía Makefile: `make dev-web`, `make build-web`,
`make lint-web` y `make type-check-web` (delegan en `pnpm --filter web`).

### 📦 Raíz del monorepo

| Comando | Descripción |
|---|---|
| `pnpm dev` | Turborepo dev (frontend) |
| `pnpm build` | Turborepo build |
| `pnpm lint` | Turborepo lint |
| `pnpm dev:web` | Frontend dev (`pnpm --filter web dev`) |
| `pnpm dev:api` | Alias de `make dev-api` |
| `pnpm build:api` | Alias de `make build-api` |
| `pnpm test:api` | Alias de `make test-api` |

---

## 🧪 Testing

**256 tests** — 3 tipos:

| Tipo | Stack | Cantidad |
|---|---|---|
| Handler tests | `testify/mock` + `gin.CreateTestContext` | 143 |
| Pure unit tests | `testing` + `testify/require` | 56 |
| Repository tests | `testcontainers-go` + Postgres 16 | 57 |

> Conteo por caso de prueba (incluye subtests de tablas): `make test-api` ejecuta 199 y `make test-api-integration` 256.

Guía completa en [`docs/api/testing.md`](docs/api/testing.md).

---

## 🌿 Flujo de ramas y PRs

`develop` es la rama de integración y la rama por defecto del repositorio. `main` es producción.
Ambas están protegidas: **solo reciben cambios por Pull Request**.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/diagrams/gitflow-dark.png">
  <img src="docs/diagrams/gitflow.png" alt="Flujo de ramas: feature/* se integra a develop con PR squash; develop pasa a main con PR y only-from-develop; cada merge dispara el deploy de staging o production.">
</picture>

| Rama | Recibe cambios | Checks obligatorios |
|---|---|---|
| `develop` | Solo PR | `backend`, `frontend` |
| `main` | Solo PR desde `develop` | `backend`, `frontend`, `only-from-develop` |

- Ramas de trabajo: `feat/`, `fix/`, `docs/`, `test/`, `chore/`, `refactor/`, `infra/`, `hotfix/`.
- `feature → develop`: squash merge. `develop → main`: merge commit.
- Un push directo a `develop` o `main` es rechazado por GitHub.
- Tras mergear a `main`, sincronizá `develop` con un PR `main → develop` (la rama está protegida).

Guía completa: [`CONTRIBUTING.md`](CONTRIBUTING.md). Detalle técnico de checks, plantillas y
protección: [`docs/github/workflows.md`](docs/github/workflows.md).

## 🤖 CI — GitHub Actions

| Workflow | Trigger | Se ejecuta si cambia |
|---|---|---|
| [`backend.yml`](.github/workflows/backend.yml) | Push/PR a `develop` o `main` | push: `apps/api/**`; PR: siempre |
| [`frontend.yml`](.github/workflows/frontend.yml) | Push/PR a `develop` o `main` | push: `apps/web/**` y lockfiles; PR: siempre |
| [`branch-guard.yml`](.github/workflows/branch-guard.yml) | PR a `main` | siempre |
| [`deploy-ecr.yml`](.github/workflows/deploy-ecr.yml) | Push a `main` o manual | `apps/api/**`, `apps/web/**`, `pnpm-lock.yaml`, `pnpm-workspace.yaml` |

- Backend: `go vet` + `go test` (handler + unit, sin Docker).
- Frontend: `pnpm install` → `lint` → `type-check` → `build`.
- Branch guard: un PR a `main` solo puede venir de `develop`.
- Dependabot: **solo alertas de seguridad**. No abre PRs ni ramas; las correcciones se hacen a mano
  en una rama normal. Ver `Security → Dependabot alerts`.
- Deploy: por ahora solo build y push de imágenes a ECR; el despliegue en AWS se implementa en las
  siguientes fases (Terraform + ECS + RDS).
- Los repo tests con Docker solo se ejecutan localmente bajo pedido.

---

## 🐶 Pre-commit hooks (Lefthook)

Al hacer `git commit`, se ejecutan validaciones según los archivos modificados:

| Job | Se ejecuta si cambian |
|---|---|
| `lint-api` | `apps/api/**/*.go` |
| `test-api` | `apps/api/**/*.go` |
| `test-api-integration` | `apps/api/**/gorm_repo.go` |
| `lint-web` | `apps/web/**/*.{ts,vue}` |
| `type-check` | `apps/web/**/*.{ts,vue}` |

Config: [`lefthook.yml`](lefthook.yml)

---

## 📚 Documentación detallada

| Recurso | Descripción |
|---|---|
| [`docs/api/commands.md`](docs/api/commands.md) | Comandos de desarrollo y testing del backend |
| [`docs/api/conventions.md`](docs/api/conventions.md) | Convenciones de código Go |
| [`docs/api/testing.md`](docs/api/testing.md) | Guía completa de testing (256 tests) |
| [`docs/web/commands.md`](docs/web/commands.md) | Comandos del frontend |
| [`docs/web/conventions.md`](docs/web/conventions.md) | Convenciones Vue/TS |
| [`docs/web/pitfalls.md`](docs/web/pitfalls.md) | Pitfalls del frontend |
| [`docs/architecture.md`](docs/architecture.md) | Arquitectura detallada |
| [`docs/github/workflows.md`](docs/github/workflows.md) | Flujo de ramas, checks y plantillas de GitHub |
| [`docs/diagrams/style.md`](docs/diagrams/style.md) | Paleta y tipografía de los diagramas |
| [`docs/adr/0001-flujo-de-ramas-develop-main.md`](docs/adr/0001-flujo-de-ramas-develop-main.md) | Decisión: `develop` → `main` |
| [`docs/adr/0002-dependabot-solo-alertas.md`](docs/adr/0002-dependabot-solo-alertas.md) | Decisión: Dependabot solo con alertas |
| [`CONTRIBUTING.md`](CONTRIBUTING.md) | Ramas, commits, tests y checklist de PR |
| [`RUNBOOK.md`](RUNBOOK.md) | Deploy, rollback, incidentes y backups |
| [`docs/rules.md`](docs/rules.md) | Reglas del proyecto |
| [`docs/library-vetting.md`](docs/library-vetting.md) | Checklist para nuevas librerías |
| [`AGENTS.md`](AGENTS.md) | Guía para agentes IA |
| [`docker-compose.aws.yml`](docker-compose.aws.yml) | Deploy EC2 con ECR |
| [`scripts/build-and-push.sh`](scripts/build-and-push.sh) | Build + push local a ECR |
| [`.github/workflows/deploy-ecr.yml`](.github/workflows/deploy-ecr.yml) | CI/CD automático a ECR |

---

## 📖 Endpoints — Swagger

```
http://localhost:8080/swagger/index.html
```

Regenerar tras cambios:

```bash
make swag
```

---

## 🏗️ Build manual (sin Docker)

```bash
# Frontend
pnpm build           # genera apps/web/dist/

# Backend
make build-api       # genera bin/server
```
