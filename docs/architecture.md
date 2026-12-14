# Arquitectura del monorepo

## Diagramas por entorno

### Desarrollo local

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="diagrams/architecture-local-dark.png">
  <img src="diagrams/architecture-local.png" alt="Desarrollo local: usuario → Web Vue/nginx → API Go → PostgreSQL en Docker Compose; Google OAuth y Swagger como integraciones.">
</picture>

El diagrama muestra el **stack local completo con Docker Compose** (`make docker-dev`): nginx sirve la
SPA Vue, la API Go habla con PostgreSQL y se integran Google OAuth y Swagger. Para desarrollo con
hot-reload, Vite corre en `:3000` y hace proxy de `/api/*` a la API en `:8080`; PostgreSQL puede correr
en `localhost` o en el contenedor `db`.

*Fuente editable: [`diagrams/architecture-local.html`](diagrams/architecture-local.html).*

### Staging

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="diagrams/architecture-staging-dark.png">
  <img src="diagrams/architecture-staging.png" alt="Staging: usuario → ALB HTTP en subred pública con NAT Gateway → ECS Fargate (web y api) en subred privada → RDS PostgreSQL; S3 Gateway Endpoint y GitHub Actions publicando imágenes en ECR.">
</picture>

`develop` se despliega en una VPC con 2 AZ (`us-east-2a` y `us-east-2b`): subred pública con ALB
HTTP y NAT Gateway, y subred privada con ECS Fargate (web + api) y RDS PostgreSQL. Un S3 Gateway
Endpoint evita que el tráfico a S3 salga por NAT; ECS sale a internet por el NAT Gateway. GitHub
Actions construye y publica las imágenes en ECR. No hay CloudFront en staging.

*Fuente editable: [`diagrams/architecture-staging.html`](diagrams/architecture-staging.html).*

### Prod

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="diagrams/architecture-dark.png">
  <img src="diagrams/architecture.png" alt="Prod: usuario → CloudFront HTTPS → ALB HTTP en subred pública con NAT Gateway → ECS Fargate (web y api) en subred privada → RDS PostgreSQL; S3 Gateway Endpoint y GitHub Actions publicando imágenes en ECR.">
</picture>

CloudFront entrega HTTPS con su dominio por defecto y reenvía por HTTP al ALB (el origen no tiene
dominio ni certificado propio). El ALB enruta `/` a ECS web y `/api/*` a ECS api. La API habla con
RDS PostgreSQL en subred privada; ECS sale a internet por el NAT Gateway y usa el S3 Gateway
Endpoint para S3. GitHub Actions publica las imágenes en ECR.

*Fuente editable: [`diagrams/architecture.html`](diagrams/architecture.html).*

### Comparación

| Aspecto | Local | Staging | Prod |
|---|---|---|---|
| Frontend | Vite `:3000` o nginx (Compose) | ECS web (nginx) | CloudFront → ECS web (nginx) |
| API | Go `:8080` | ECS api (Go/Gin) | ECS api (Go/Gin) |
| Base de datos | Contenedor PostgreSQL | RDS PostgreSQL privada | RDS PostgreSQL privada |
| Ingress | `localhost:3000` | ALB HTTP | CloudFront HTTPS → ALB HTTP |
| Imágenes | Build local | ECR staging | ECR prod |
| Deploy | `make dev-api` / `make docker-dev` | PR a `develop` (Fase 4) | PR `develop → main` (Fase 4) |
| Secretos | `.env` local | Secrets Manager | Secrets Manager |
| Logs | Consola / Docker | CloudWatch Logs | CloudWatch Logs |

El estilo y las fuentes de los diagramas están en [`diagrams/style.md`](diagrams/style.md).

## Estructura general

```
my_pets_monorepo/
├── apps/
│   ├── api/        # Backend — Go 1.25 + Gin + GORM
│   └── web/        # Frontend — Vue 3 + Vite + TS + TanStack Query
├── .github/workflows/  # CI, branch guard y deploy a ECR
├── docs/           # Documentación (api, web, github, adr, diagrams)
├── infra/terraform/    # Infraestructura AWS: staging y prod
├── docker-compose.prod.yml  # Stack local tipo producción
├── docker-compose.aws.yml   # Legado: deploy EC2 con imágenes de ECR
├── Makefile        # Comandos Go, frontend, Docker y Terraform
├── package.json    # pnpm workspaces root + Turborepo
├── pnpm-workspace.yaml
└── turbo.json
```

## Infraestructura AWS (Terraform)

La infraestructura vive en [`../infra/terraform/`](../infra/terraform/README.md). Región
**`us-east-2`** (el SCP de la organización bloquea otras regiones).

| Entorno | State remoto | Root module |
|---|---|---|
| staging | `s3://afperdomo-my-pets-tfstate/staging/terraform.tfstate` | `infra/terraform/environments/staging` |
| prod | `s3://afperdomo-my-pets-tfstate/prod/terraform.tfstate` | `infra/terraform/environments/prod` |

- Bucket S3 **dedicado al proyecto**, con versioning, cifrado, Block Public Access y TLS obligatorio.
- State remoto con `use_lockfile`; un state independiente por entorno, sin workspaces.
- El bucket se crea con `infra/terraform/bootstrap/state` (state local, una sola vez).
- `allowed_account_ids` y `default_tags` en el provider.
- Los `terraform.tfvars` reales están ignorados; se versionan los `.example`.
- Módulos: `ecr`, `network` y `rds` implementados; `ecs`, `alb`, `observability` y `cloudfront` previstos.
- Red por entorno: VPC `10.20.0.0/16` (staging) y `10.30.0.0/16` (prod), 2 subredes públicas para
  ALB/NAT, 2 privadas para ECS/RDS, NAT Gateway con EIP, S3 Gateway Endpoint y security groups
  `alb`, `ecs` y `rds`.
- Base de datos: RDS PostgreSQL 16 privado en las 2 subredes privadas, con backup de 1 día en
  staging y 7 días en prod, `deletion_protection` y snapshot final en prod. La contraseña se genera
  con `random_password` y el `DATABASE_URL` se guarda en Secrets Manager (`my-pets-<env>-database-url`).

Comandos: [`../infra/terraform/README.md`](../infra/terraform/README.md). READMEs por entorno:
[`staging`](../infra/terraform/environments/staging/README.md) y
[`prod`](../infra/terraform/environments/prod/README.md).

## Backend API (`apps/api/`)

**Entrypoint:** `cmd/server/main.go`

**Dominios** (en `internal/domain/<name>/`):
- `auth` — login local, Google OAuth, JWT, refresh
- `dashboard` — resumen de métricas
- `exam` — exámenes veterinarios CRUD
- `health` — liveness check (`GET /health`)
- `health_catalog` — catálogo de vacunas/desparasitaciones
- `health_record` — registros de salud de mascotas
- `pet` — mascotas CRUD
- `setup` — configuración inicial (primer usuario)
- `user` — usuarios CRUD
- `vaccine_application` — aplicaciones de vacunas

**Paquetes internos compartidos:** `config/`, `database/`, `middleware/`, `models/`, `server/`, `validation/`

**Cableado:** `internal/server/server.go` crea repos compartidos (`userRepo`), instancia handlers por dominio, y registra rutas en grupos público (`/api/v1`, sin JWT) y protegido (`/api/v1` con middleware JWT).

## Frontend web (`apps/web/`)

**Entrypoint:** `src/main.ts`

**Estructura de `src/`:**
- `composables/` — hooks TanStack Query (CRUD + cache invalidation)
- `services/` — llamadas HTTP
- `stores/` — Pinia (sesión, UI)
- `router/` — rutas y navigation guards
- `types/` — interfaces TypeScript
- `constants/` — constantes con `const` objects (no TS enum)
- `utils/` — funciones puras
- `schemas/` — validación Zod para formularios (vee-validate)
- `views/` — páginas, sufijo `View`
- `components/` — componentes reutilizables

## Comandos del monorepo (raíz)

| Comando | Descripción |
|---|---|
| `pnpm install` | Instalar dependencias JS |
| `pnpm dev` | Dev server frontend (Turborepo) |
| `pnpm build` | Build producción frontend (Turborepo) |
| `pnpm lint` | Lint frontend (Turborepo) |
| `make docker-dev` | Levantar Postgres + API + frontend |
| `make docker-down` | Detener Docker |
| `make docker-logs` | Seguir logs de los servicios |
| `make dev-web` | Vite dev server en `:3000` |
| `make build-web` | Build de producción del frontend |
| `make lint-web` | Oxlint + ESLint del frontend |
| `make type-check-web` | Chequeo de tipos con `vue-tsc` |
| `make tf-fmt` | Formatear Terraform |
| `make tf-validate` | Validar staging y prod |
| `make tf-plan-staging` | Plan de staging |
| `make tf-apply-staging` | Aplicar el plan guardado de staging |
| `make tf-destroy-staging` | Destruir staging |
| `make tf-plan-prod` | Plan de prod |
| `make tf-apply-prod` | Aplicar el plan guardado de prod |
| `make tf-destroy-prod` | Destruir prod (con confirmación reforzada) |

## Autenticación

- Cookies HttpOnly: `access_token` (20 min), `refresh_token` (20 días)
- No se usa localStorage
- `authStore.initSession()` se llama **antes** de `app.mount()` en `main.ts`

## Docker Compose

`docker-compose.prod.yml` define un stack local tipo producción: `db` (Postgres 16-alpine), `api`
(build multi-stage con `Dockerfile.prod`) y `web` (build con `Dockerfile.prod` + nginx). `web`
publica el puerto `80`; `api` y `db` quedan en la red interna. Se usará para pruebas locales; en AWS
staging/prod se usa ECS + RDS, no Compose.

`docker-compose.aws.yml` es el flujo legado de EC2 con imágenes de ECR. Se retira cuando ECS esté
validado (Fase 6).

En desarrollo, Vite corre en `:3000` y hace proxy de `/api/*` a la API en `:8080`.
