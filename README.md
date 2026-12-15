# 🐾 My Pets Monorepo

![Go](https://img.shields.io/badge/Go-1.25-00ADD8?style=flat-square&logo=go&logoColor=white)
![Gin](https://img.shields.io/badge/Gin-008ECF?style=flat-square&logo=gin&logoColor=white)
![GORM](https://img.shields.io/badge/GORM-00ADD8?style=flat-square)
![Vue](https://img.shields.io/badge/Vue-3-4FC08D?style=flat-square&logo=vuedotjs&logoColor=white)
![TypeScript](https://img.shields.io/badge/TypeScript-5.9-3178C6?style=flat-square&logo=typescript&logoColor=white)
![Vite](https://img.shields.io/badge/Vite-7-646CFF?style=flat-square&logo=vite&logoColor=white)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-16-4169E1?style=flat-square&logo=postgresql&logoColor=white)
![Docker](https://img.shields.io/badge/Docker-2496ED?style=flat-square&logo=docker&logoColor=white)

![pnpm](https://img.shields.io/badge/pnpm-10-F69220?style=flat-square&logo=pnpm&logoColor=white)
![Turborepo](https://img.shields.io/badge/Turborepo-2-EF4444?style=flat-square&logo=turborepo&logoColor=white)
![TanStack Query](https://img.shields.io/badge/TanStack_Query-5-FF4154?style=flat-square&logo=tanstack&logoColor=white)
![Pinia](https://img.shields.io/badge/Pinia-3-FFD859?style=flat-square&logo=pinia&logoColor=black)
![Zod](https://img.shields.io/badge/Zod-3-3E67B1?style=flat-square&logo=zod&logoColor=white)
![Terraform](https://img.shields.io/badge/Terraform-1.10-7B42BC?style=flat-square&logo=terraform&logoColor=white)
![AWS](https://img.shields.io/badge/AWS-FF9900?style=flat-square)
![GitHub Actions](https://img.shields.io/badge/GitHub_Actions-2088FF?style=flat-square&logo=githubactions&logoColor=white)

[![Backend CI](https://github.com/afperdomo2/my_pets_monorepo/actions/workflows/backend.yml/badge.svg?branch=develop)](https://github.com/afperdomo2/my_pets_monorepo/actions/workflows/backend.yml)
[![Frontend CI](https://github.com/afperdomo2/my_pets_monorepo/actions/workflows/frontend.yml/badge.svg?branch=develop)](https://github.com/afperdomo2/my_pets_monorepo/actions/workflows/frontend.yml)
[![Security scan](https://github.com/afperdomo2/my_pets_monorepo/actions/workflows/security.yml/badge.svg?branch=develop)](https://github.com/afperdomo2/my_pets_monorepo/actions/workflows/security.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

> Gestión de mascotas — API REST con Go + Gin y frontend Vue 3 + TypeScript.

---

## 📸 Capturas

Vistas principales de la aplicación en local (datos de prueba, tema claro).

| Login | Inicio |
|---|---|
| <img src="docs/screenshots/login.webp" alt="Pantalla de inicio de sesión con el panel de marca de My Pets"> | <img src="docs/screenshots/inicio.webp" alt="Dashboard con mascotas registradas, tareas pendientes y próximas tareas de salud"> |
| Acceso con correo o Google. | Resumen de mascotas, salud y tareas pendientes. |

| Mascotas | Vacunas |
|---|---|
| <img src="docs/screenshots/mascotas.webp" alt="Listado de mascotas en tarjetas con búsqueda y límite de mascotas"> | <img src="docs/screenshots/vacunas.webp" alt="Vacunas: próximas aplicaciones e historial de vacunación"> |
| Registro de mascotas con búsqueda y edición. | Próximas aplicaciones e historial de vacunación. |

| Detalle de mascota · Vacunas | Detalle de mascota · Exámenes |
|---|---|
| <img src="docs/screenshots/mascota-vacunas.webp" alt="Detalle de la mascota Nala en la pestaña de vacunas con su carnet de vacunación"> | <img src="docs/screenshots/mascota-examenes.webp" alt="Detalle de la mascota Nala en la pestaña de exámenes con su historial"> |
| Carnet de vacunación y datos de la mascota. | Historial de exámenes con estados programado y completado. |

| Guía de salud | Usuarios |
|---|---|
| <img src="docs/screenshots/guia-salud.webp" alt="Guía de salud con el catálogo de vacunas, frecuencias y especies"> | <img src="docs/screenshots/usuarios.webp" alt="Gestión de usuarios con roles, mascotas asignadas y acceso"> |
| Catálogo de esquemas preventivos por especie. | Gestión de accesos, roles y límite de mascotas. |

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
├── .github/workflows/       # CI, deploy a ECR y Terraform
├── .github/ISSUE_TEMPLATE/  # Plantillas de bug y propuesta
├── CONTRIBUTING.md          # Guía de contribución
├── RUNBOOK.md               # Operación, deploy e incidentes
├── docs/
│   ├── api/                 # Comandos, convenciones y testing backend
│   ├── web/                 # Comandos, convenciones y pitfalls frontend
│   ├── diagrams/            # Arquitectura y flujo de ramas (HTML + PNG)
│   ├── screenshots/         # Capturas de la app para el README
│   ├── github/              # Flujo de ramas, checks y plantillas
│   ├── adr/                 # Decisiones de arquitectura y proceso
│   ├── architecture.md      # Arquitectura detallada
│   ├── library-vetting.md   # Checklist para nuevas librerías
│   └── rules.md             # Reglas del proyecto
├── infra/terraform/         # Terraform: staging y prod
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
| Terraform | 1.10+ (infraestructura AWS) |
| AWS CLI | v2 (credenciales e infraestructura) |

---

## 🧭 Arquitectura

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/diagrams/architecture-prod-detail-dark.png">
  <img src="docs/diagrams/architecture-prod-detail.png" alt="Detalle de producción: usuario → CloudFront HTTPS → ALB HTTP origin en subred pública con NAT Gateway; subred privada con ECS Fargate web/api (2 tareas cada uno) y RDS PostgreSQL; Internet Gateway, VPC Endpoint S3, ECR, Secrets Manager, roles IAM de ECS, bloque punteado de observabilidad y costos (CloudWatch logs · alarmas · dashboard → SNS → email y AWS Budgets → email) y GitHub Actions publicando imágenes en ECR.">
</picture>

En **prod**, CloudFront entrega HTTPS sin dominio propio y reenvía por HTTP al ALB; el ALB solo acepta tráfico del prefix list de CloudFront y enruta `/` a ECS web y `/api/*` a ECS api. La API habla con RDS PostgreSQL en subred privada, ECS sale a internet por NAT Gateway, usa Secrets Manager para sus secretos, escribe logs en CloudWatch y el tráfico a S3 usa un Gateway Endpoint. `APP_URL` y `FRONTEND_URL` usan la URL HTTPS de CloudFront y las cookies de sesión se marcan `Secure` detrás del proxy. Un bloque punteado de observabilidad y costos muestra CloudWatch, SNS y email, más AWS Budgets hacia email. GitHub Actions publica las imágenes en ECR.

En **local** con `pnpm dev`, Vite sirve la SPA en `:3000` y hace proxy de `/api/*` a la API en `:8080`; con `make docker-dev`, el stack completo se levanta en Docker Compose. En **staging** se usa la misma topología que prod pero con ALB HTTP directo, sin CloudFront.

Los diagramas de los tres entornos están en [`docs/architecture.md`](docs/architecture.md). La fuente editable del diagrama detallado de prod es [`docs/diagrams/architecture-prod-detail.html`](docs/diagrams/architecture-prod-detail.html). El detalle de recursos y flujos de staging está en [`docs/architecture-staging.md`](docs/architecture-staging.md). El ciclo completo de despliegue, Terraform, GitHub Environments y secrets/variables está en [`docs/deploy.md`](docs/deploy.md).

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
| `POSTGRES_PASSWORD` | Contraseña de PostgreSQL | `change-this-password-in-prod` |
| `JWT_SECRET` | Secreto para firmar tokens JWT | `change-this-to-a-random-secret-in-prod` |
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

> **Nota:** esta sección describe el despliegue anterior en EC2. El proyecto está migrando a
> **Terraform + ECS Fargate + RDS**; la infraestructura nueva vive en
> [`infra/terraform/`](infra/terraform/) y se implementa por fases. La sección queda como referencia
> del flujo manual anterior hasta completar la Fase 6.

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

Los workflows [`deploy-staging.yml`](.github/workflows/deploy-staging.yml) y
[`deploy-prod.yml`](.github/workflows/deploy-prod.yml) construyen y publican imágenes con tag SHA en
ECR y actualizan las task definitions y servicios ECS: staging desde `develop` y prod desde `main`
con aprobación del environment `production`.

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

### ☁️ Terraform (desde la raíz)

| Comando | Descripción |
|---|---|
| `make tf-fmt` | Formatear todos los archivos Terraform |
| `make tf-validate` | `init -backend=false` + `validate` de bootstrap, staging y prod |
| `make tf-bootstrap-plan` | Plan del bucket de state (una vez) |
| `make tf-bootstrap-apply` | Aplicar el bucket de state (una vez) |
| `make tf-plan-staging` | Plan de staging (requiere credenciales AWS) |
| `make tf-apply-staging` | Aplicar el `tfplan` guardado de staging |
| `make tf-destroy-staging` | Destruir staging (pide confirmación) |
| `make tf-plan-prod` | Plan de prod (requiere credenciales AWS) |
| `make tf-apply-prod` | Aplicar el `tfplan` guardado de prod |
| `make tf-destroy-prod` | Destruir prod (requiere escribir `prod` y confirmar) |

Detalle de state remoto, credenciales y buenas prácticas: [`infra/terraform/README.md`](infra/terraform/README.md).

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
  <img src="docs/diagrams/gitflow.png" alt="Flujo de ramas: feature/* se integra a develop con PR squash; develop pasa a main con PR y only-from-develop; cada merge dispara el deploy de staging o prod.">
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
| [`security.yml`](.github/workflows/security.yml) | Push/PR a `develop` o `main` | siempre (gitleaks sobre el historial) |
| [`branch-guard.yml`](.github/workflows/branch-guard.yml) | PR a `main` | siempre |
| [`deploy-staging.yml`](.github/workflows/deploy-staging.yml) | Push a `develop` o manual | `apps/api/**`, `apps/web/**`, `package.json`, `pnpm-lock.yaml`, `pnpm-workspace.yaml`, workflow, script de deploy ECS |
| [`deploy-prod.yml`](.github/workflows/deploy-prod.yml) | Push a `main` o manual | `apps/api/**`, `apps/web/**`, `package.json`, `pnpm-lock.yaml`, `pnpm-workspace.yaml`, workflow, script de deploy ECS |
| [`terraform-plan.yml`](.github/workflows/terraform-plan.yml) | PR a `develop`/`main` o manual | `infra/terraform/**`, workflows de Terraform |
| [`terraform-staging.yml`](.github/workflows/terraform-staging.yml) | Push a `develop` o manual | `infra/terraform/**`, workflow |
| [`terraform-prod.yml`](.github/workflows/terraform-prod.yml) | Push a `main` o manual | `infra/terraform/**`, workflow |

- Backend: `go vet` + `go test -race` (handler + unit, sin Docker) + `govulncheck` informativo.
- Frontend: `pnpm install` → `lint` → `type-check` → `build` → presupuesto de bundle (300 KB gzip).
- Security: `gitleaks` escanea secretos en el historial de git.
- Branch guard: un PR a `main` solo puede venir de `develop`.
- Dependabot: **solo alertas de seguridad**. No abre PRs ni ramas; las correcciones se hacen a mano
  en una rama normal. Ver `Security → Dependabot alerts`.
- Deploy: build, push de imágenes a ECR y actualización de task definitions y servicios ECS
  (`develop` → staging, `main` → prod con aprobación del environment `production`).
- Terraform: plan en PR; apply de staging al mergear a `develop`; apply de prod con aprobación del
  environment `production`. El flujo completo está en [`docs/deploy.md`](docs/deploy.md).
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
| `lint-terraform` | `infra/terraform/**/*.{tf,tfvars}` |

Config: [`lefthook.yml`](lefthook.yml)

---

## 📚 Documentación detallada

| Recurso | Descripción |
|---|---|
| [`docs/api/commands.md`](docs/api/commands.md) | Comandos de desarrollo y testing del backend |
| [`docs/api/conventions.md`](docs/api/conventions.md) | Convenciones de código Go |
| [`docs/api/testing.md`](docs/api/testing.md) | Guía completa de testing (277 tests) |
| [`docs/api/requests.http`](docs/api/requests.http) | Colección HTTP de endpoints con variables |
| [`docs/web/commands.md`](docs/web/commands.md) | Comandos del frontend |
| [`docs/web/architecture.md`](docs/web/architecture.md) | Diagrama de componentes, capas y rutas del frontend |
| [`docs/web/conventions.md`](docs/web/conventions.md) | Convenciones Vue/TS |
| [`docs/web/pitfalls.md`](docs/web/pitfalls.md) | Pitfalls del frontend |
| [`docs/architecture.md`](docs/architecture.md) | Arquitectura por entorno (local, staging, prod) |
| [`docs/deploy.md`](docs/deploy.md) | Pipeline completo: local, PR, workflows, Terraform, environments y despliegue |
| [`infra/terraform/README.md`](infra/terraform/README.md) | Terraform, state remoto y comandos |
| [`infra/terraform/environments/staging/README.md`](infra/terraform/environments/staging/README.md) | Variables, state y comandos de staging |
| [`infra/terraform/environments/prod/README.md`](infra/terraform/environments/prod/README.md) | Variables, state y comandos de prod |
| [`docs/github/workflows.md`](docs/github/workflows.md) | Flujo de ramas, checks y plantillas de GitHub |
| [`docs/diagrams/style.md`](docs/diagrams/style.md) | Paleta y tipografía de los diagramas |
| [`docs/adr/0001-flujo-de-ramas-develop-main.md`](docs/adr/0001-flujo-de-ramas-develop-main.md) | Decisión: `develop` → `main` |
| [`docs/adr/0002-dependabot-solo-alertas.md`](docs/adr/0002-dependabot-solo-alertas.md) | Decisión: Dependabot solo con alertas |
| [`docs/adr/0003-frontend-vue-pinia-tanstack-vue-router.md`](docs/adr/0003-frontend-vue-pinia-tanstack-vue-router.md) | Decisión: stack de frontend (Vue, Pinia, TanStack Query, Router) |
| [`SECURITY.md`](SECURITY.md) | Política de reporte de vulnerabilidades y SLA |
| [`LICENSE`](LICENSE) | Licencia MIT |
| [`CONTRIBUTING.md`](CONTRIBUTING.md) | Ramas, commits, tests, Definition of Done y checklist de PR |
| [`RUNBOOK.md`](RUNBOOK.md) | Deploy, rollback, incidentes y backups |
| [`docs/rules.md`](docs/rules.md) | Reglas del proyecto |
| [`docs/library-vetting.md`](docs/library-vetting.md) | Checklist para nuevas librerías |
| [`AGENTS.md`](AGENTS.md) | Guía para agentes IA |
| [`docker-compose.aws.yml`](docker-compose.aws.yml) | Deploy EC2 con ECR |
| [`scripts/build-and-push.sh`](scripts/build-and-push.sh) | Build + push local a ECR |
| [`.github/workflows/deploy-staging.yml`](.github/workflows/deploy-staging.yml) | Build + push a ECR y deploy a ECS de staging |
| [`.github/workflows/deploy-prod.yml`](.github/workflows/deploy-prod.yml) | Build + push a ECR y deploy a ECS de prod |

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
