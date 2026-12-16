# 🚨 RUNBOOK — My Pets

Guía operativa para desarrollo, despliegue, rollback e incidentes.

> **Estado:** Fase 1 (gobierno del repositorio). La infraestructura AWS (Terraform + ECS + RDS)
> se incorpora en las fases 2–5. Los comandos marcados con `TODO` se completan cuando existan
> los recursos y outputs de Terraform.

## 0. En 30 segundos

| Síntoma | Ir a |
|---|---|
| El CI está en rojo | [3.1](#31-ci-en-rojo) |
| La API no arranca en local | [3.2](#32-la-api-no-arranca-en-local) |
| No puedo pushear a `develop` o `main` | [2.1](#21-ramas-y-prs) |
| Un deploy de staging/prod falla | [3.3](#33-deploy-ecs-falla) |
| ALB responde 502/503 | [3.4](#34-alb-502503) |
| La API no conecta a RDS | [3.5](#35-la-api-no-conecta-a-rds) |
| Google OAuth falla o no setea cookies | [3.6](#36-google-oauth-y-cookies) |
| Necesito destruir staging o prod | [2.5](#25-destruir-entornos) |
| Necesito rotar una credencial | [6](#6-secretos-y-rotación) |
| Hay alertas de Dependabot | [3.10](#310-dependabot-alerts) |
| Se agotaron los créditos del Free plan | [7](#7-costos-y-free-plan) |

**Dónde está cada cosa**

| Pieza | Local | AWS |
|---|---|---|
| Frontend | `http://localhost:3000` | ALB/CloudFront (`TODO` Fase 3) |
| API | `http://localhost:8080` | ALB/CloudFront `/api/*` (`TODO`) |
| PostgreSQL | contenedor `db:5432` | RDS (`TODO` Fase 2) |
| Swagger | `http://localhost:8080/swagger/index.html` | no expuesto en AWS |
| Imágenes | build local | ECR (`TODO` Fase 2) |
| Logs | `docker compose logs` | CloudWatch Logs (`TODO` Fase 3) |
| Estado Terraform | — | S3 `afperdomo-tfstate` (`TODO` Fase 2) |

## 1. Mapa de entornos

### Local

```
Browser :3000 ──► Vite ──/api──► Go :8080 ──► Postgres container :5432
```

### Staging (`develop`)

```
PR a develop ──merge──► GitHub Actions ──► ECR staging ──► ECS Fargate
                                                              │
                                                            ALB ──► RDS
```

### Prod (`main`)

```
PR develop → main ──merge + aprobación──► GitHub Actions ──► ECR prod ──► ECS Fargate
                                                                            │
                                                            CloudFront ──► ALB ──► RDS
```

## 2. Operación rutinaria

### 2.1 Ramas y PRs

- `develop` y `main` están protegidas: **solo PR**.
- Un push directo es rechazado por GitHub.
- Para trabajar:

```bash
git switch develop
git pull
git switch -c feat/mi-cambio
# ... cambios ...
git push -u origin feat/mi-cambio
gh pr create --base develop --fill
```

- El PR debe pasar `backend` y `frontend`.
- La promoción a prod es un PR `develop → main`; `only-from-develop` lo valida.
- Tras mergear a `main`, sincronizar `develop`. Como está protegida, la sincronización va por PR:

```bash
gh pr create --base develop --head main \
  --title "chore: sincronizar develop con main" \
  --body "Sincroniza develop con el merge commit de main."
```

### 2.2 Desarrollo local

```bash
cp .env.example .env
make docker-dev            # stack completo
make docker-logs           # logs
make docker-down           # detener
```

O sin contenedores para API/web:

```bash
make dev-api               # :8080
pnpm dev                   # :3000
```

### 2.3 Tests

```bash
make test-api
make lint-api
make test-api-integration  # requiere Docker
pnpm --filter web lint
pnpm --filter web type-check
pnpm --filter web build
```

### 2.4 Deploy

El flujo completo de despliegue está en [`docs/deploy.md`](docs/deploy.md): local, PR, workflows,
Terraform, staging, promoción a producción, environments y rollback.

Resumen operativo:

| Entorno | Acción | Resultado esperado |
|---|---|---|
| Staging | mergear un PR a `develop` | build/push a ECR staging, deploy ECS staging y Terraform staging |
| Prod | mergear `develop → main` + aprobación | build/push a ECR prod, deploy ECS prod y Terraform prod con aprobación |

El deploy a ECS lo hacen los workflows `deploy-staging.yml` y `deploy-prod.yml`: el job
`build-push` publica las imágenes y el job `deploy` usa
`.github/scripts/deploy-ecs-service.sh` para registrar una nueva revisión de task definition,
actualizar los servicios y esperar a que el rollout quede estable. En prod, el job `deploy` requiere
aprobación del environment `production`.

### 2.5 Destruir entornos

> ⚠️ **Solo para este proyecto de práctica.** En un entorno real, prod no se destruye:
> se aplican backups, ventanas de mantenimiento y un plan de recuperación.

**Staging** (sin retención de datos):

```bash
cd infra/terraform/environments/staging
terraform destroy
```

**Prod** (con snapshot final de RDS):

```bash
cd infra/terraform/environments/prod
# Si deletion_protection = true, desactivarla primero:
terraform apply -var="deletion_protection=false"
terraform destroy
```

Notas:

- `skip_final_snapshot` y `final_snapshot_identifier` se definen en Terraform.
- Los snapshots de RDS y las imágenes de ECR generan un costo mínimo; limpialos si no los usás.
- Antes de destruir, verificá que no haya un deploy en curso.
- Después de destruir, revisá AWS Settings → Billing para confirmar que no quedan recursos.

### 2.6 Logs

Local:

```bash
make docker-logs
docker compose -f docker-compose.prod.yml logs -f api
```

AWS (`TODO` Fase 3):

```bash
aws logs tail /ecs/my-pets-staging-api --follow --region us-east-2
aws logs tail /ecs/my-pets-prod-api --follow --region us-east-2
```

### 2.7 Rollback

El procedimiento normal está en [`docs/deploy.md`](docs/deploy.md#7-rollback). ECS usa task
definitions inmutables y circuit breaker de despliegue con rollback automático.

Para listar las últimas revisiones de una task definition:

```bash
aws ecs list-task-definitions \
  --family-prefix my-pets-prod-api \
  --sort DESC \
  --status ACTIVE \
  --query 'taskDefinitionArns[:5]' \
  --output table \
  --region us-east-2
```

Para volver a una revisión anterior:

```bash
aws ecs update-service \
  --cluster my-pets-prod \
  --service my-pets-prod-api \
  --task-definition my-pets-prod-api:<REVISION_ANTERIOR> \
  --region us-east-2
```

Repetí el mismo procedimiento para `my-pets-prod-web` si el problema afecta al frontend. El circuit
breaker de ECS también hace rollback automático cuando detecta que el nuevo deployment no llega a
estabilizarse.

**Frontend y caché:** los assets de Vite llevan hash en el nombre y nginx los sirve con
`Cache-Control: public, max-age=31536000, immutable`; `index.html` responde `no-cache`.
CloudFront usa `Managed-CachingDisabled`. Basta con volver la task definition de ECS web a una
revisión anterior; no hace falta invalidación manual de caché.

### 2.8 ECR y credenciales AWS

```bash
export AWS_REGION=us-east-2
export AWS_ACCOUNT_ID=537695480579

aws ecr get-login-password --region "$AWS_REGION" \
  | docker login --username AWS --password-stdin \
      "$AWS_ACCOUNT_ID.dkr.ecr.$AWS_REGION.amazonaws.com"
```

## 3. Playbooks de incidente

### 3.1 CI en rojo

1. Abrí el run en GitHub Actions y localizá el primer job que falla.
2. Reproducí local:

```bash
make lint-api
make test-api
pnpm --filter web lint
pnpm --filter web type-check
```

3. Si es un check “Expected” que nunca corrió, revisá que el workflow tenga el trigger correcto
   y que el nombre del job coincida con la protección de rama.
4. Si el fallo viene de una dependencia vulnerable, abrí una rama `chore/deps-...` y seguí el
   procedimiento de [3.10](#310-dependabot-alerts). No hay PRs automáticos de Dependabot.

### 3.2 La API no arranca en local

```bash
# 1. ¿Existe .env?
ls -la .env apps/api/.env

# 2. ¿Postgres está sano?
docker compose -f docker-compose.prod.yml ps
docker compose -f docker-compose.prod.yml logs db

# 3. ¿El puerto está ocupado?
ss -ltnp | grep 8080

# 4. Log completo
make dev-api
```

Causas frecuentes: `DATABASE_URL` mal formada, Postgres no healthy, `JWT_SECRET` vacío (la API
usa un default inseguro y loguea un warning), migración fallida.

### 3.3 Deploy ECS falla

1. Revisá el run de GitHub Actions: si falló `build-push`, la imagen no llegó a ECR; si falló
   `deploy`, el script `.github/scripts/deploy-ecs-service.sh` muestra el estado del rollout y los
   eventos del servicio.
2. Si en prod el job quedó esperando, falta aprobar el environment `production`.
3. Revisá los eventos del servicio:

```bash
aws ecs describe-services \
  --cluster <CLUSTER> \
  --services <SERVICE> \
  --region us-east-2 \
  --query 'services[0].events[0:10]'
```

4. Revisá los logs del task en CloudWatch.
5. Causas frecuentes: imagen inexistente en ECR, tag sin permisos, task role sin permisos, secreto
   mal referenciado, health check del ALB fallando, CPU/memoria insuficiente o un Rollout `FAILED`
   por deployment circuit breaker. Ante un `FAILED`, el circuit breaker hace rollback automático;
   para volver manualmente a la revisión anterior seguí el procedimiento de la sección
   [2.7](#27-rollback).

### 3.4 ALB 502/503

- **502:** el target cerró la conexión o el contenedor no escucha en el puerto esperado.
- **503:** no hay targets healthy.

Revisá:

```bash
aws elbv2 describe-target-health \
  --target-group-arn <TARGET_GROUP_ARN> \
  --region us-east-2
```

Verificá el health check (`/health` para API, `/` para web), el puerto del contenedor y el
security group del ALB hacia el service.

### 3.5 La API no conecta a RDS

- Confirmá que RDS está `available` y en subredes privadas.
- Confirmá que el security group de RDS permite `5432` desde el security group de ECS.
- Verificá `DATABASE_URL` inyectada desde Secrets Manager.
- Probá desde un task con ECS Exec (`TODO` Fase 3):

```bash
aws ecs execute-command \
  --cluster <CLUSTER> \
  --task <TASK_ID> \
  --container api \
  --interactive \
  --command "/bin/sh"
```

### 3.6 Google OAuth y cookies

- `APP_URL` debe ser la URL pública **HTTPS** (CloudFront o dominio).
- El redirect URI autorizado en Google debe ser exactamente
  `${APP_URL}/api/v1/auth/google/callback`.
- Detrás de ALB/CloudFront el API ve HTTP; la API decide `Secure` para las cookies con
  `CloudFront-Forwarded-Proto`, `X-Forwarded-Proto` y fallback a `APP_URL` HTTPS. Si el login no
  persiste, revisá que CloudFront reenvíe el header y que `APP_URL` sea la URL HTTPS correcta.
- En local, el redirect URI es `http://localhost:8080/api/v1/auth/google/callback`.

### 3.7 ECR auth falla

- El token de ECR dura 12 horas; volvé a hacer login.
- Verificá que el usuario/rol de CI tenga `ecr:GetAuthorizationToken` y push sobre el repo correcto.
- Confirmá la región `us-east-2`.

### 3.8 Terraform state lock

Si un apply quedó colgado:

```bash
cd infra/terraform/environments/<entorno>
terraform force-unlock <LOCK_ID>
```

Solo hacerlo si estás seguro de que no hay otro apply en curso.

### 3.9 CloudFront 403/502

- Confirmá que la distribución use el dominio por defecto de CloudFront y que el origen sea el DNS
  del ALB por HTTP (`http-only`).
- **403/504 desde CloudFront:** revisá que el security group del ALB permita TCP 80 desde el prefix
  list `com.amazonaws.global.cloudfront.origin-facing` y que el ALB siga activo.
- **502:** el target group no tiene targets sanos o el ALB devolvió una respuesta inválida; revisá
  ECS y `/health`.
- La distribución usa `Managed-CachingDisabled` y `Managed-AllViewerExceptHostHeader`: no debe
  cachear `/api/*` ni reenviar el header `Host` del viewer. Si el login no persiste, revisá
  `CloudFront-Forwarded-Proto` y las cookies `Secure` (sección 3.6).
- Si hay que revertir la publicación HTTPS, se puede deshabilitar la distribución en Terraform y
  volver temporalmente a las URLs del ALB; documentar el cambio y validar el acceso directo antes de
  quitar la restricción del security group.

### 3.10 Dependabot alerts

Este proyecto usa **Dependabot solo con alertas**: no hay PRs ni ramas automáticas.

1. Abrí **Security → Dependabot alerts** en GitHub.
2. Filtrá por severidad `critical` y `high`.
3. Para verlas desde la CLI:

```bash
gh api --paginate \
  'repos/afperdomo2/my_pets_monorepo/dependabot/alerts?state=open&severity=critical&per_page=100' \
  --jq '.[] | {number, package: .dependency.package.name, manifest: .dependency.manifest_path, summary: .security_advisory.summary}'
```

4. Identificá si el paquete es directo o transitivo:
   - Directo: actualizá `apps/api/go.mod` o `apps/web/package.json` y el lockfile.
   - Transitivo: actualizá el paquete padre o aplicá un override en `pnpm-workspace.yaml`.
5. Creá una rama `chore/deps-<paquete>` desde `develop`, aplicá el cambio y corré:

```bash
make test-api
pnpm --filter web lint
pnpm --filter web type-check
```

6. Abrí un PR normal a `develop`. Si es un major, revisá el changelog y probá la app.
7. Si no hay parche disponible, documentá la mitigación o el riesgo aceptado en el PR y no cierres la
   alerta sin justificación.

> No actives automated security fixes: volvería a crear ramas y PRs automáticos.

El check `backend` también ejecuta `govulncheck` de forma **informativa**
(`continue-on-error: true`) porque hoy existen vulnerabilidades conocidas en dependencias que se
corrigen por este mismo flujo manual. Cuando el reporte quede limpio, quitale el
`continue-on-error` al paso en `.github/workflows/backend.yml` para que pase a bloquear.

### 3.11 Alarmas y dashboard de CloudWatch

- Dashboard: consola CloudWatch → Dashboards → `my-pets-staging` o `my-pets-prod`.
- Topic SNS: `my-pets-<env>-alarms`; confirmar el email de suscripción la primera vez.
- Alarmas principales: CPU/memoria de ECS, 5xx del ALB, latencia del ALB, hosts no saludables de
  los target groups y CPU/espacio libre de RDS.
- Ante una alarma, revisar el dashboard y los logs `/ecs/my-pets-<env>-api` y
  `/ecs/my-pets-<env>-web`; el presupuesto mensual se consulta en AWS Budgets.

### 3.12 Releases y versionado

- Al mergear `develop → main`, el workflow `Release` ejecuta `semantic-release` y crea el tag
  `vX.Y.Z` más la GitHub Release con las notas; no commitea `CHANGELOG.md` ni requiere secretos de
  AWS.
- La release base `v1.0.0` se creó manualmente; no crear tags nuevos a mano salvo decisión
  explícita.
- Mapeo: `fix` → PATCH, `feat` → MINOR, `BREAKING CHANGE`/`!` → MAJOR; `docs`, `test`, `ci`,
  `chore`, `refactor`, `perf`, `build` e `infra` no generan release.
- Consultar releases:

  ```bash
  gh release list
  gh release view vX.Y.Z
  ```

- Si el workflow `Release` falla después del merge, revisar los logs del job en GitHub Actions y
  reintentarlo desde la UI o con `gh run rerun <run-id> --failed`.

## 4. Comandos de rescate

```bash
# --- Repo ---
git status
git fetch --all --prune
gh pr checks

# --- Backend ---
make test-api
make lint-api
make build-api

# --- Frontend ---
pnpm --filter web lint
pnpm --filter web type-check
pnpm --filter web build

# --- Docker local ---
docker compose -f docker-compose.prod.yml ps
docker compose -f docker-compose.prod.yml logs -f
docker compose -f docker-compose.prod.yml down

# --- AWS (TODO Fase 2+) ---
aws sts get-caller-identity
aws ecr describe-repositories --region us-east-2
aws ecs list-clusters --region us-east-2
aws rds describe-db-instances --region us-east-2
```

## 5. Datos: backup y restauración

### Local

```bash
docker compose -f docker-compose.prod.yml exec -T db \
  pg_dump -U my_pets_user my_pets > backup.sql
```

Prueba de restore local automatizada (verificada el 2026-12-15):

```bash
./scripts/test-db-restore.sh
```

### RDS

- Backups automáticos configurados en Terraform (`backup_retention_period = 1` en plan Free; 7 en Paid).
- RPO objetivo actual: 24 h (plan Free); RTO objetivo: 1 h.
- Antes de un cambio riesgoso, crear snapshot manual:

```bash
aws rds create-db-snapshot \
  --db-instance-identifier <DB_INSTANCE> \
  --db-snapshot-identifier my-pets-<entorno>-$(date +%Y%m%d%H%M) \
  --region us-east-2
```

- Restauración: crear una instancia desde el snapshot y actualizar el secreto `DATABASE_URL`.
- Tras cada restore real, actualizar este RUNBOOK con la fecha, duración y validaciones realizadas.

## 6. Secretos y rotación

| Secreto | Dónde vive | Rotación |
|---|---|---|
| `AWS_ACCESS_KEY_ID` / `AWS_SECRET_ACCESS_KEY` (CI) | GitHub Secrets | manual, ante duda o fuga |
| `DATABASE_URL` | AWS Secrets Manager | al rotar la password de RDS |
| `JWT_SECRET` | AWS Secrets Manager | invalida sesiones activas |
| `GOOGLE_CLIENT_SECRET` | AWS Secrets Manager | desde Google Cloud Console |
| `.env` local | tu máquina (ignorado) | cuando cambie el entorno |

Reglas:

- Nunca commitear secretos.
- Si se filtra una access key: desactivarla en IAM, crear una nueva, actualizar GitHub Secrets y
  revisar CloudTrail.
- Las claves de CI son de larga duración (elección del proyecto). Rotarlas periódicamente.

## 7. Costos y Free plan

- El proyecto usa el **Free plan** de AWS basado en créditos.
- Verificá créditos y estado en **AWS Settings → Billing**.
- Recursos que más consumen: ECS Fargate, ALB, RDS y CloudFront.
- Para ahorrar:
  - Destruir staging después de cada prueba.
  - Pausar/destruir prod cuando no se use.
  - Mantener retención de logs baja (7–30 días).
  - Revisar imágenes y snapshots viejos.
- Presupuesto en AWS Budgets: `my-pets-monthly-budget`, límite **$25 USD/mes** (account-wide, creado solo desde prod).
  - Avisos al 50%, 80% y 100% real y 100% proyectado a los emails de `TF_ALARM_EMAILS`.
  - Ajustar el límite con `monthly_budget_usd` en prod y aplicar Terraform.

## 7.1 SLIs/SLOs básicos

Objetivos operativos por entorno (medidos con CloudWatch mensualmente):

| SLI | SLO objetivo | Señal / alarma |
|---|---|---|
| Disponibilidad web+API | 99.5% de requests exitosas | hosts no saludables, 5xx del ALB |
| Latencia API/ALB | promedio < 1.5 s en ventanas de 5 min | `*-alb-latency` |
| Tasa de errores 5xx | < 1% de requests | `*-alb-target-5xx` y `*-alb-elb-5xx` |
| Salud de base de datos | CPU < 80%, almacenamiento libre > 2 GiB | alarmas RDS |

El error budget mensual se deriva de 99.5% de disponibilidad (~3.6 h/mes). Si se agota, priorizar
correcciones y revisar despliegues recientes antes de nuevas funcionalidades.

## 8. Mantenimiento del runbook

- Actualizá este archivo cuando cambie un comando, un nombre de recurso o un procedimiento.
- Si un incidente requirió un paso nuevo, agregalo al playbook correspondiente.
- Revisá el RUNBOOK al cerrar cada fase de infraestructura.
