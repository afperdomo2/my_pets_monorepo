# 🤝 Contribuir a My Pets

Gracias por querer aportar. Este documento explica cómo está organizado el repositorio, cómo
trabajar localmente y qué se espera de un Pull Request.

## 📋 Antes de empezar

| Herramienta | Versión mínima |
|---|---|
| Go | 1.25+ |
| Node.js | 22+ |
| pnpm | 10+ |
| Docker + Compose | Cualquier versión reciente |
| Terraform | 1.10+ (solo para infraestructura) |
| AWS CLI | v2 (solo para infraestructura) |

Leé también:

- [`README.md`](README.md) — arranque, arquitectura y comandos.
- [`RUNBOOK.md`](RUNBOOK.md) — operación, deploy, rollback e incidentes.
- [`docs/deploy.md`](docs/deploy.md) — pipeline completo, Terraform, GitHub Environments y secrets/variables.
- [`AGENTS.md`](AGENTS.md) — guía compacta para agentes de IA.

## 🚀 Puesta en marcha

```bash
pnpm install
cp .env.example .env        # completar valores locales
make docker-dev             # Postgres + API + frontend en contenedores
```

O por separado:

```bash
make dev-api                # API con hot-reload en :8080
pnpm dev                    # Vite en :3000 con proxy /api → :8080
```

### Hooks de Git

`pnpm install` instala los hooks de [Lefthook](https://lefthook.dev/). Antes de cada commit se
ejecutan los checks que correspondan según los archivos modificados:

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

Si un hook falla, corregí el problema antes de commitear. No uses `--no-verify` salvo una
emergencia justificada.

## 🌿 Ramas y Pull Requests

Hay dos ramas permanentes:

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/diagrams/gitflow-dark.png">
  <img src="docs/diagrams/gitflow.png" alt="Flujo de ramas: feature/* se integra a develop con PR squash; develop pasa a main con PR y only-from-develop; cada merge dispara el deploy de staging o prod.">
</picture>

*Fuente editable: [`docs/diagrams/gitflow.html`](docs/diagrams/gitflow.html). Detalle de checks y
protección: [`docs/github/workflows.md`](docs/github/workflows.md). Pipeline de despliegue:
[`docs/deploy.md`](docs/deploy.md).*

| Rama | Recibe cambios | Protección |
|---|---|---|
| `develop` | Solo PR | Push directo bloqueado; checks obligatorios |
| `main` | Solo PR desde `develop` | Push directo bloqueado; checks + `only-from-develop` |

> `develop` es la rama por defecto del repositorio. Los PR de trabajo apuntan ahí.

### Ramas de trabajo

Creá una rama corta **desde `develop`**, con prefijo por tipo de cambio:

| Prefijo | Uso |
|---|---|
| `feat/` | Funcionalidad nueva |
| `fix/` | Corrección de bug |
| `docs/` | Solo documentación |
| `test/` | Solo tests |
| `chore/` | Build, dependencias, CI, configuración |
| `refactor/` | Cambio interno sin cambiar comportamiento |
| `infra/` | Terraform / AWS |
| `hotfix/` | Corrección urgente de producción |

```bash
git switch develop
git pull
git switch -c feat/descripcion-corta
```

- Un PR por cambio coherente. Evitá mezclar refactor + feature + formateo.
- `feature → develop`: PR y **squash merge**.
- `develop → main`: PR y **merge commit** (no squash).
- No hagas push directo a `develop` ni a `main`: están protegidas.
- **Hotfix:** `hotfix/… → develop → main`. No hay excepciones al guard.
- Tras mergear `develop → main`, sincronizá para evitar divergencia. Como `develop` está protegida,
  la sincronización también va por PR:

```bash
gh pr create --base develop --head main \
  --title "chore: sincronizar develop con main" \
  --body "Sincroniza develop con el merge commit de main."
```

### Checks obligatorios

| Check | Qué valida | Dónde corre |
|---|---|---|
| `backend` | `go vet` + tests de handler/unit con `-race` + `govulncheck` informativo | `develop` y `main` |
| `frontend` | lint + type-check + test + build + presupuesto de bundle | `develop` y `main` |
| `gitleaks` | Escaneo de secretos en el historial | `develop` y `main` |
| `only-from-develop` | El PR a `main` viene de `develop` | solo `main` |

Los checks de `backend` y `frontend` corren en **todos los PR** para que la protección de ramas
no quede esperando un check que nunca se ejecutó. `Terraform Plan` corre solo si cambia
`infra/terraform/**` y hoy es informativo.

## 📝 Commits

Usamos [Conventional Commits](https://www.conventionalcommits.org/):

```
feat(pets): agregar filtro por especie
fix(auth): renovar cookie de acceso antes de expirar
docs(runbook): documentar rollback de ECS
chore(ci): actualizar actions/checkout
infra(terraform): agregar módulo de RDS
```

Reglas:

- Mensaje en español, imperativo y corto.
- Un commit por cambio lógico; evitá commits gigantes.
- El hook `commit-msg` valida el formato localmente; semantic-release calcula la próxima versión a
  partir de los commits que llegan a `main`.
- No commitees secretos, archivos `.env`, `*.tfvars` con valores reales ni dumps de base.

## ✅ Tests obligatorios

### Backend

```bash
make test-api                 # handler + unit (~2s)
make lint-api                 # go vet
make test-api-integration     # repo tests con Postgres (Docker, ~5 min)
```

- `test-api` debe pasar antes de cada PR.
- `test-api-integration` se corre bajo pedido o antes de mergear cambios de repositorio.
- Si agregás o modificás tests, actualizá la tabla de cobertura en `docs/api/testing.md`.

### Frontend

```bash
pnpm --filter web lint
pnpm --filter web type-check
pnpm --filter web test
pnpm --filter web build
```

El type-check es **obligatorio** después de cambios en `.ts`/`.vue`; no alcanza con el linter.
Los tests de lógica pura del frontend corren con Vitest (`src/utils/*.test.ts`, entorno `node`).

## 🧱 Convenciones

### Backend (Go)

- Estructura por dominio en `apps/api/internal/domain/<name>/`.
- Repositorios detrás de interfaces; los handlers no conocen GORM.
- Errores con wrapping (`%w`) y `errors.Is/As` cuando corresponda.
- Tests table-driven con `testify`.

### Frontend (Vue/TypeScript)

- Vue 3 + Composition API + `<script setup lang="ts">`.
- Enums como `const` objects, **no** `enum` de TypeScript.
- Servicios HTTP en `src/services/`, hooks de TanStack Query en `src/composables/`.
- Schemas Zod en `src/schemas/` para formularios con vee-validate.
- Los tipos TypeScript deben reflejar exactamente los structs Go.

## 🗄️ Base de datos

- GORM `AutoMigrate` corre al iniciar la API (`internal/database/`).
- En local podés usar el Postgres de `docker-compose.prod.yml` o uno propio.
- No ejecutes migraciones destructivas contra staging/prod sin backup y ventana acordada.
- Datos de prueba: ver `FAKE_DATA.md` (ignorado por git).

## 📚 Documentación

- `README.md`: arranque, comandos, arquitectura de producción y variables.
- `docs/api/`, `docs/web/`: convenciones y comandos por capa.
- `docs/architecture.md`: arquitectura por entorno (local, staging, prod).
- `docs/github/workflows.md`: flujo de ramas, checks, plantillas y protección.
- `docs/deploy.md`: pipeline completo de despliegue y configuración de GitHub/Terraform.
- `docs/adr/`: decisiones de arquitectura y proceso.
- `docs/diagrams/`: diagramas editables y sus exports; el estilo está en `docs/diagrams/style.md`.
- `RUNBOOK.md`: operación e incidentes.
- Si tu cambio agrega un procedimiento operativo, actualizá el RUNBOOK.

## ✅ Definition of Done

Un cambio se considera terminado cuando cumple todo lo aplicable a su alcance:

- [ ] El código respeta las convenciones del proyecto y compila sin warnings nuevos.
- [ ] Tiene tests para la lógica nueva o modificada (handler/unit en backend; lógica pura en
  frontend cuando aplique).
- [ ] `make test-api` y `make lint-api` pasan en verde (backend).
- [ ] `pnpm --filter web lint`, `pnpm --filter web type-check`, `pnpm --filter web test` y
  `pnpm --filter web build` pasan en verde (frontend).
- [ ] Si se creó, modificó o eliminó un endpoint, se regeneró Swagger con `make swag`.
- [ ] La documentación afectada quedó actualizada (`README`, `docs/`, `RUNBOOK.md`, ADR si cambia
  una decisión).
- [ ] La checklist correspondiente (`docs/api/checklist.md` o `docs/web/checklist.md`) se actualizó
  si el cambio completa un ítem.
- [ ] No se agregaron secretos, `.env` reales ni `terraform.tfvars` con valores reales.
- [ ] Si cambió infraestructura, `terraform fmt -check` y `terraform validate` pasan y se revisó el
  plan.
- [ ] El CI está en verde y el PR cumple el checklist de Pull Request.
- [ ] Si el cambio afecta operación o despliegue, el procedimiento quedó documentado en `RUNBOOK.md`.

## 🔍 Checklist de Pull Request

- [ ] El PR apunta a `develop` (salvo la promoción `develop → main`).
- [ ] `make test-api` en verde.
- [ ] `pnpm --filter web lint`, `pnpm --filter web type-check` y `pnpm --filter web test` en verde.
- [ ] La lógica nueva trae tests.
- [ ] Actualicé la documentación afectada.
- [ ] Si toqué infraestructura, revisé `terraform plan`.
- [ ] No incluí secretos.
- [ ] El CI está en verde.

## 🐞 Bugs, ideas y seguridad

- Bugs reproducibles: issue con la plantilla **Bug**.
- Funcionalidades o mejoras: issue con la plantilla **Propuesta**.
- Revisá [`RUNBOOK.md`](RUNBOOK.md) antes de abrir un bug de operación.
- **No abras un issue público para vulnerabilidades o credenciales expuestas.** Rotá la credencial
  y avisá al mantenedor por un canal privado.

### Dependencias y Dependabot

Este repositorio usa **Dependabot solo para alertas**:

- No hay `dependabot.yml`, no se abren PRs automáticos y no se crean ramas `dependabot/**`.
- Las alertas se consultan en **Security → Dependabot alerts**.
- Para corregir una dependencia: creá una rama `chore/deps-<paquete>`, actualizá el manifiesto y el
  lockfile, corré los tests y abrí un PR normal a `develop`.
- Priorizá severidad **critical** y **high**; las moderadas/low pueden agruparse en un PR de
  mantenimiento.
- Si la actualización es un major, revisá el changelog y la compatibilidad antes de mergear.
- No hace falta crear issues por cada alerta; el tablero de Security es la fuente de verdad.

## 🚀 Releases y despliegue

El pipeline completo —desde el commit local y Lefthook hasta staging y producción, incluyendo
Terraform, GitHub Environments, secrets y variables— está en [`docs/deploy.md`](docs/deploy.md).

### Releases

Las releases son automáticas con [semantic-release](https://semantic-release.gitbook.io/) al
mergear `develop → main`. **No se edita la versión a mano**: se calcula desde los Conventional
Commits y queda como tag `vX.Y.Z` y GitHub Release con las notas.

| Commits incluidos | Versión |
|---|---|
| `fix` | PATCH (`1.0.1`) |
| `feat` | MINOR (`1.1.0`) |
| `feat!` o `BREAKING CHANGE:` | MAJOR (`2.0.0`) |
| `docs`, `test`, `ci`, `chore`, `refactor`, `perf`, `build`, `infra` | Sin release |

- La release base `v1.0.0` se creó manualmente; las siguientes son automáticas.
- El changelog vive en **GitHub Releases**; no se commitea `CHANGELOG.md`.
- Si el workflow `Release` falla después del merge, revisá los logs y reintentá el job desde
  GitHub Actions; ver [`RUNBOOK.md`](RUNBOOK.md) §3.12.
- Decisión y alternativas en
  [`docs/adr/0004-versionado-y-releases-con-semantic-release.md`](docs/adr/0004-versionado-y-releases-con-semantic-release.md).

### Despliegue

Resumen:

- `develop` dispara build/push a ECR staging y apply de Terraform staging.
- `main` dispara build/push a ECR prod y Terraform prod con aprobación del environment `production`.
- El deploy automático a ECS llega en la Fase 4.
- Si un deploy falla, seguí el rollback del [`RUNBOOK.md`](RUNBOOK.md).

## ☁️ AWS y Terraform

- La región es **`us-east-2`**. El SCP de la organización bloquea ECR/EC2 en otras regiones.
- La infraestructura vive en `infra/terraform/` (se incorpora en la Fase 2).
- Nunca commitees `terraform.tfstate`, `*.tfplan` ni `terraform.tfvars` con valores reales.
- Antes de un `apply`: `terraform fmt -check`, `terraform validate` y leer el `plan`.
- Las credenciales de CI se guardan como GitHub Secrets; no en el repositorio.

## 🔐 Secretos

- `.env`, `.env.local` y `*.tfvars` están ignorados por git.
- No pegues claves en issues, PRs, logs ni capturas.
- Si una credencial se filtra: rotala en AWS, actualizá el secret en GitHub y documentá el incidente
  en el RUNBOOK.
