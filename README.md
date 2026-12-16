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

> Gestión de mascotas — API REST con Go + Gin y frontend Vue 3 + TypeScript. · [English README](README.en.md)

---

## 📸 Capturas

Vistas principales de la aplicación en local (datos de prueba, tema claro).

| Login | Inicio |
|---|---|
| <img src="docs/screenshots/login.webp" alt="Pantalla de inicio de sesión con el panel de marca de My Pets"> | <img src="docs/screenshots/inicio.webp" alt="Dashboard con mascotas registradas, tareas pendientes, tomas de medicamentos y próximas tareas de salud"> |
| Acceso con correo o Google. | Resumen de mascotas, salud, medicamentos y tareas pendientes. |

| Hoy | Mascotas |
|---|---|
| <img src="docs/screenshots/hoy.webp" alt="Vista Hoy con la rutina diaria, tomas de medicamentos, próximos eventos de salud y citas"> | <img src="docs/screenshots/mascotas.webp" alt="Listado de mascotas en tarjetas con búsqueda, filtros y límite de mascotas"> |
| Rutina y medicamentos del día, eventos y citas próximas. | Registro de mascotas con búsqueda y edición. |

| Vacunas | Detalle de mascota · Vacunas |
|---|---|
| <img src="docs/screenshots/vacunas.webp" alt="Vacunas: próximas aplicaciones e historial de vacunación de todas las mascotas"> | <img src="docs/screenshots/mascota-vacunas.webp" alt="Detalle de la mascota Nala en la pestaña de vacunas con su carnet de vacunación"> |
| Próximas aplicaciones e historial de vacunación. | Carnet de vacunación y datos de la mascota. |

| Detalle de mascota · Exámenes | Detalle de mascota · Medicamentos |
|---|---|
| <img src="docs/screenshots/mascota-examenes.webp" alt="Detalle de la mascota Nala en la pestaña de exámenes con su historial"> | <img src="docs/screenshots/mascota-medicamentos.webp" alt="Detalle de la mascota Nala en la pestaña de medicamentos con tratamientos activos y registro de tomas"> |
| Historial de exámenes con estados programado y completado. | Tratamientos, dosis, horarios y registro de tomas. |

| Detalle de mascota · Rutina | Detalle de mascota · Peso |
|---|---|
| <img src="docs/screenshots/mascota-rutina.webp" alt="Detalle de la mascota Nala en la pestaña de rutina con tareas recurrentes y últimos registros"> | <img src="docs/screenshots/mascota-peso.webp" alt="Detalle de la mascota Nala en la pestaña de peso con gráfica de evolución e historial"> |
| Tareas recurrentes de cuidado y últimos registros. | Evolución de peso con gráfica e historial. |

| Gastos | Citas |
|---|---|
| <img src="docs/screenshots/gastos.webp" alt="Vista de gastos por mascota y categoría con resumen mensual y movimientos"> | <img src="docs/screenshots/citas.webp" alt="Agenda de citas veterinarias con próximas citas, estados y acciones"> |
| Gastos por mascota y categoría con resumen mensual. | Agenda de visitas, controles y vacunación. |

| Reportes | Guía de salud |
|---|---|
| <img src="docs/screenshots/reportes.webp" alt="Reportes con cobertura preventiva, estado sanitario por mascota e informes y certificados"> | <img src="docs/screenshots/guia-salud.webp" alt="Guía de salud con el catálogo de vacunas, frecuencias y especies"> |
| Cobertura preventiva por mascota, informes y certificados. | Catálogo de esquemas preventivos por especie. |

| Usuarios | Ficha de emergencia |
|---|---|
| <img src="docs/screenshots/usuarios.webp" alt="Gestión de usuarios con roles, mascotas asignadas y acceso"> | <img src="docs/screenshots/ficha-emergencia.webp" alt="Ficha de emergencia de la mascota Nala con identificación, alertas médicas, medicamentos y contactos"> |
| Gestión de accesos, roles y límite de mascotas. | Ficha imprimible con datos críticos y contactos. |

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
├── scripts/                 # Utilidades de CI (check-bundle-size.mjs)
├── AGENTS.md                # Guía para agentes IA
├── docker-compose.prod.yml  # Producción local (build multi-stage)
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
  <img src="docs/diagrams/architecture-prod-detail.png" alt="Detalle de producción: usuario → CloudFront HTTPS → ALB HTTP origin en subred pública con NAT Gateway; subred privada con ECS Fargate web/api (2 tareas cada uno) y RDS PostgreSQL; Internet Gateway, VPC Endpoint S3, ECR, Secrets Manager, Google OAuth (login externo vía NAT 443), roles IAM de ECS, bloque punteado de observabilidad y costos (CloudWatch logs · alarmas · dashboard → SNS → email y AWS Budgets → email) y GitHub Actions publicando imágenes en ECR.">
</picture>

En **prod**, CloudFront entrega HTTPS sin dominio propio y reenvía por HTTP al ALB; el ALB solo acepta tráfico del prefix list de CloudFront y enruta `/` a ECS web y `/api/*` a ECS api. La API habla con RDS PostgreSQL en subred privada, ECS sale a internet por NAT Gateway, usa Secrets Manager para sus secretos, escribe logs en CloudWatch y el tráfico a S3 usa un Gateway Endpoint. El login con Google OAuth usa la misma salida HTTPS por NAT Gateway en el puerto 443. `APP_URL` y `FRONTEND_URL` usan la URL HTTPS de CloudFront y las cookies de sesión se marcan `Secure` detrás del proxy. Un bloque punteado de observabilidad y costos muestra CloudWatch, SNS y email, más AWS Budgets hacia email. GitHub Actions publica las imágenes en ECR.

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

## ☁️ AWS (Terraform + ECS Fargate + RDS)

El despliegue en AWS usa **Terraform + ECS Fargate + RDS**, no Docker Compose ni EC2. Los
workflows de GitHub Actions publican las imágenes por SHA en ECR y actualizan las task definitions
y servicios ECS: staging desde `develop` y prod desde `main` con aprobación del environment
`production`. En prod, CloudFront publica por HTTPS delante del ALB.

- Arquitectura: [`docs/architecture.md`](docs/architecture.md)
- Pipeline de despliegue: [`docs/deploy.md`](docs/deploy.md)
- Infraestructura: [`infra/terraform/README.md`](infra/terraform/README.md)
- Operación y rollback: [`RUNBOOK.md`](RUNBOOK.md)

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
| `make seed-dev` | Cargar datos falsos en el Postgres de desarrollo (`demo@mypets.local` / `Password123!`) | ❌ |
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

El compose por defecto es `docker-compose.prod.yml`; se puede cambiar con `COMPOSE_FILE`.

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
| `pnpm test` | Vitest (lógica pura, sin jsdom) |

También disponible desde la raíz vía Makefile: `make dev-web`, `make build-web`,
`make lint-web`, `make type-check-web` y `make test-web` (delegan en `pnpm --filter web`).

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

## 🚀 Versiones y releases

El proyecto usa **Semantic Versioning** (`vX.Y.Z`) y releases automáticas con **semantic-release**
al mergear `develop` en `main`.

| Commits | Versión |
|---|---|
| `fix` | PATCH |
| `feat` | MINOR |
| `feat!` / `BREAKING CHANGE` | MAJOR |
| `docs`, `test`, `ci`, `chore`, `refactor`, `perf`, `build`, `infra` | Sin release |

Cada release queda en [GitHub Releases](https://github.com/afperdomo2/my_pets_monorepo/releases) con
el tag `vX.Y.Z` y las notas generadas desde los commits. No se versiona un `CHANGELOG.md` ni se
edita la versión a mano; detalles en
[ADR-0004](docs/adr/0004-versionado-y-releases-con-semantic-release.md).

## 🤖 CI — GitHub Actions

| Workflow | Trigger | Se ejecuta si cambia |
|---|---|---|
| [`backend.yml`](.github/workflows/backend.yml) | Push/PR a `develop` o `main` | push: `apps/api/**`; PR: siempre |
| [`frontend.yml`](.github/workflows/frontend.yml) | Push/PR a `develop` o `main` | push: `apps/web/**` y lockfiles; PR: siempre |
| [`security.yml`](.github/workflows/security.yml) | Push/PR a `develop` o `main` | siempre (gitleaks sobre el historial) |
| [`branch-guard.yml`](.github/workflows/branch-guard.yml) | PR a `main` | siempre |
| [`release.yml`](.github/workflows/release.yml) | Push a `main` | siempre (tag `vX.Y.Z` y GitHub Release; no usa AWS) |
| [`deploy-staging.yml`](.github/workflows/deploy-staging.yml) | Push a `develop` o manual | `apps/api/**`, `apps/web/**`, `package.json`, `pnpm-lock.yaml`, `pnpm-workspace.yaml`, workflow, scripts de deploy ECS y smoke test |
| [`deploy-prod.yml`](.github/workflows/deploy-prod.yml) | Push a `main` o manual | `apps/api/**`, `apps/web/**`, `package.json`, `pnpm-lock.yaml`, `pnpm-workspace.yaml`, workflow, scripts de deploy ECS y smoke test |
| [`terraform-plan.yml`](.github/workflows/terraform-plan.yml) | PR a `develop`/`main` o manual | `infra/terraform/**`, workflows de Terraform |
| [`terraform-staging.yml`](.github/workflows/terraform-staging.yml) | Push a `develop` o manual | `infra/terraform/**`, workflow |
| [`terraform-prod.yml`](.github/workflows/terraform-prod.yml) | Push a `main` o manual | `infra/terraform/**`, workflow |

- Backend: `go vet` + `go test -race` (handler + unit, sin Docker) + `govulncheck` informativo.
- Frontend: `pnpm install` → `lint` → `type-check` → `test` → `build` → presupuesto de bundle (300 KB gzip).
- Security: `gitleaks` escanea secretos en el historial de git.
- Branch guard: un PR a `main` solo puede venir de `develop`.
- Release: semantic-release analiza los commits desde el último tag y crea la GitHub Release con
  tag `vX.Y.Z`; no hace commits ni PRs.
- Dependabot: **solo alertas de seguridad**. No abre PRs ni ramas; las correcciones se hacen a mano
  en una rama normal. Ver `Security → Dependabot alerts`.
- Deploy: build, push de imágenes a ECR, actualización de task definitions y servicios ECS
  (`develop` → staging, `main` → prod con aprobación del environment `production`) y smoke test
  post-deploy contra la web y la API.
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
| `test-web` | `apps/web/**/*.{ts,vue}` |
| `lint-terraform` | `infra/terraform/**/*.{tf,tfvars}` |
| `commit-msg` | todos los commits (valida Conventional Commits) |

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

### Flujo API por CLI

```bash
# 1. Login (guarda cookies de sesión)
curl -i -c cookies.txt -X POST http://localhost:8080/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"demo@mypets.local","password":"Password123!"}'

# 2. Listar mascotas
curl -s -b cookies.txt 'http://localhost:8080/api/v1/pets?page=1&per_page=10'

# 3. Crear mascota (devuelve 201 + Location)
curl -i -b cookies.txt -X POST http://localhost:8080/api/v1/pets \
  -H 'Content-Type: application/json' -H 'Idempotency-Key: demo-1' \
  -d '{"name":"Nala","species":"dog","size":"medium","birth_date":"2024-01-01"}'
```

---

## 🏗️ Build manual (sin Docker)

```bash
# Frontend
pnpm build           # genera apps/web/dist/

# Backend
make build-api       # genera bin/server
```
