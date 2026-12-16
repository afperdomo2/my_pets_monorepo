# Despliegue — My Pets

Este es el documento central del ciclo de despliegue del proyecto. Cubre el recorrido completo:
desarrollo local, pre-commit hooks, PR a `develop`, workflows de CI/CD, Terraform, staging,
promoción a `main`, aprobación de producción y despliegue en prod.

> **Documentos relacionados**
>
> - Gobierno de ramas, PRs, checks obligatorios y protección: [`github/workflows.md`](github/workflows.md).
> - Arquitectura AWS detallada: [`architecture.md`](architecture.md) y [`architecture-staging.md`](architecture-staging.md).
> - Usuarios, policies y permisos de AWS: [`aws/iam.md`](aws/iam.md).
> - Operación, incidentes y recuperación: [`../RUNBOOK.md`](../RUNBOOK.md).
> - Infraestructura y comandos de Terraform: [`../infra/terraform/README.md`](../infra/terraform/README.md).
> - Diagramas y convenciones visuales: [`diagrams/style.md`](diagrams/style.md).

## Estado actual

| Área | Estado | Detalle |
|---|---|---|
| Desarrollo local | Operativo | Vite, API Go, PostgreSQL local o Docker Compose y Lefthook |
| CI de aplicación | Operativo | `backend` y `frontend` en PR y push |
| Build/push a ECR | Operativo | `deploy-staging.yml` y `deploy-prod.yml`, tag SHA |
| Terraform CI | Operativo | `terraform-plan`, `terraform-staging` y `terraform-prod` |
| Staging 2.4–2.6 | Aplicado en AWS | Red, RDS, Secrets Manager, ALB, ECS Fargate, roles IAM y logs; aplicación accesible por ALB |
| Deploy automático a ECS | Operativo (Fase 4) | `deploy-staging.yml` y `deploy-prod.yml` publican en ECR y actualizan task definitions y servicios ECS; prod requiere aprobación del environment `production` |
| Producción | Aplicado en AWS | Red, RDS, Secrets Manager, ALB, ECS Fargate (2 tareas por servicio), roles IAM y logs; aplicación accesible por ALB |
| Observabilidad 2.7 | Implementado | Módulo `observability`: SNS por email, alarmas CloudWatch, dashboard por entorno y presupuesto mensual de $25 USD |
| CloudFront prod | Implementado en Terraform (Fase 5) | HTTPS con dominio por defecto de CloudFront, ALB restringido al prefix list de CloudFront y cookies `Secure`; queda aplicar/validar al recrear prod |
| Google OAuth | Pendiente de credenciales | Campos vacíos en `my-pets-<env>-app-secrets` |

> **Nota del plan Free de AWS:** la cuenta está en plan Free, por lo que RDS de prod usa
> `db.t4g.micro` single-AZ y backup de 1 día. Al pasar a plan Paid, cambiar prod a `db.t4g.small` y
> `backup_retention_period = 7`.

## Diagrama del pipeline

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="diagrams/deploy-pipeline-dark.png">
  <img src="diagrams/deploy-pipeline.png" alt="Pipeline de despliegue: local, PR a develop, merge a develop con build a ECR, deploy a ECS y Terraform staging, verificación de staging, PR a main, merge a main con aprobación de production, Terraform prod, deploy a ECS y build a ECR; Fase 5 para CloudFront queda pendiente.">
</picture>

*Fuentes editables: [`diagrams/deploy-pipeline.html`](diagrams/deploy-pipeline.html) y
[`diagrams/deploy-pipeline-dark.html`](diagrams/deploy-pipeline-dark.html) (Diagram Design).*

El pipeline tiene dos ideas centrales:

- **Terraform** crea y actualiza la infraestructura AWS.
- **Los workflows de aplicación** construyen y publican imágenes en ECR y actualizan las task
  definitions y servicios ECS.
- El deploy automático a ECS está implementado en la **Fase 4**.
- CloudFront en prod está implementado en Terraform en la **Fase 5**; falta aplicarlo y validarlo al
  recrear prod.

## Etapas del despliegue

### 1. Local

El desarrollador prepara el entorno y ejecuta las validaciones antes de commitear:

```bash
pnpm install
cp apps/api/.env.example apps/api/.env   # opcional: OAuth/JWT local
make dev-api                             # API con hot-reload
pnpm dev                                 # frontend Vite :3000
```

Los hooks de **Lefthook** se ejecutan al crear el commit y validan solo lo que cambió:

| Hook | Se ejecuta si cambian | Qué hace |
|---|---|---|
| `lint-api` | `apps/api/**/*.go` | `go vet` |
| `test-api` | `apps/api/**/*.go` | Tests handler + unit |
| `test-api-integration` | `apps/api/**/gorm_repo.go` | Tests de repositorio con Docker |
| `lint-web` | `apps/web/**/*.{ts,vue}` | Oxlint + ESLint |
| `type-check` | `apps/web/**/*.{ts,vue}` | `vue-tsc --build` |
| `lint-terraform` | `infra/terraform/**/*.{tf,tfvars}` | Formato/validación de Terraform |

Después del commit, se crea una rama de trabajo y se pushea:

```bash
git switch develop
git pull
git switch -c feat/mi-cambio
git commit -m "feat: mi cambio"
git push -u origin feat/mi-cambio
```

No se commitean `.env`, `terraform.tfvars`, `*.tfstate`, `*.tfplan` ni credenciales de AWS.

### 2. PR a `develop`

Se abre el PR contra `develop` con `gh pr create --base develop --fill`.

| Check | Workflow | Qué valida | ¿Bloquea el merge? |
|---|---|---|---|
| `backend` | `.github/workflows/backend.yml` | `go vet` + tests handler/unit | Sí, por protección de rama |
| `frontend` | `.github/workflows/frontend.yml` | lint, type-check y build | Sí, por protección de rama |
| `Terraform Plan` | `.github/workflows/terraform-plan.yml` | plan de staging y prod, sin apply | No; corre solo si cambia `infra/terraform/**` |

`Terraform Plan` es informativo y no está configurado hoy como required check. Si el PR no toca
infraestructura, ese workflow no se ejecuta. La protección de ramas actual exige `backend` y
`frontend` en `develop`; en `main` exige además `only-from-develop`.

### 3. Merge a `develop`

Al mergear, GitHub Actions puede disparar varios workflows de forma independiente:

| Workflow | Se dispara si cambia | Qué hace | Apply Terraform |
|---|---|---|---|
| `backend.yml` | `apps/api/**` | Lint y tests | No |
| `frontend.yml` | `apps/web/**` o lockfiles | Lint, type-check y build | No |
| `deploy-staging.yml` | apps, lockfiles, workflow o script de deploy | Build y push a ECR staging con tag SHA; deploy ECS (environment `staging`) | No |
| `terraform-staging.yml` | `infra/terraform/**` o el propio workflow | Plan + apply de infraestructura staging | Sí, environment `staging` |

Importante: **los workflows no tienen dependencia entre sí**. Si un PR modifica aplicación e
infraestructura a la vez, `deploy-staging` y `terraform-staging` corren en paralelo. GitHub Actions
no garantiza que uno termine antes que el otro. Si el cambio de infraestructura afecta a ECS, hay
que coordinar ambos workflows o ejecutar el deploy después del apply.

El apply de 2.6 en staging creó el ALB, los servicios ECS, los roles IAM, el secreto de aplicación y
los log groups. Las task definitions usan la imagen inicial `a17c624` de ECR; los deploys
posteriores reemplazan la revisión con el SHA del commit.

### 4. Verificación de staging

Después del apply:

| Verificación | Cómo |
|---|---|
| Infraestructura | `make tf-plan-staging` debe quedar sin cambios |
| ALB | `terraform output -raw alb_dns_name` / `api_url` |
| Servicios ECS | `aws ecs describe-services --cluster my-pets-staging ...` |
| Deploy ECS | El job `deploy-staging` actualiza las task definitions y espera `rolloutState = COMPLETED` en ambos servicios |
| Logs | `/ecs/my-pets-staging-api` y `/ecs/my-pets-staging-web` en CloudWatch |
| Base de datos | RDS `available`, privada, con el security group `rds` |
| Secreto | `my-pets-staging-database-url` y `my-pets-staging-app-secrets` |

La verificación funcional debe incluir login local, una operación de lectura/escritura contra RDS y
la respuesta del ALB en `/` y `/api/*`.

### 5. PR `develop` → `main`

La promoción a producción se hace con un PR desde `develop`:

```bash
gh pr create --base main --head develop --fill
```

En este PR:

- corre `only-from-develop`, que exige que el origen sea `develop`;
- corren `backend` y `frontend`;
- puede correr `Terraform Plan` para prod si el PR modifica `infra/terraform/**`;
- **no se aplica nada**.

### 6. Merge a `main`

Al mergear a `main`:

| Workflow | Comportamiento |
|---|---|
| `deploy-prod.yml` | Build y push de imágenes con tag SHA a ECR prod; luego el job `deploy-prod` espera aprobación del environment `production` y actualiza las task definitions y servicios ECS |
| `terraform-prod.yml` | Espera aprobación del environment `production`; después hace plan + apply |
| `backend.yml` / `frontend.yml` | Verificaciones de push según los paths modificados |

`production` tiene required reviewer (`afperdomo2`) y solo permite ramas protegidas. La aprobación
del job de deploy ECS ocurre **después** del build/push a ECR y **antes** de registrar la nueva
revisión de task definition y actualizar los servicios. El job de Terraform pide la misma
aprobación antes de ejecutar el plan y el apply.

El deploy de prod ya actualiza ECS. Si el merge cambia `infra/terraform/**`, `terraform-prod` pide
aprobación y aplica los cambios; si cambia la aplicación, `deploy-prod` publica imágenes y actualiza
ECS. Ambos workflows son independientes y pueden correr en paralelo si el merge toca app e
infraestructura; conviene coordinarlos cuando el deploy dependa del cambio de infraestructura. Al
recrear prod desde cero, aplicar primero la infraestructura y después ejecutar el deploy de
imágenes (por ejemplo con `workflow_dispatch` de `deploy-prod.yml`).

### Deploy ECS desde GitHub Actions

Los workflows `deploy-staging.yml` y `deploy-prod.yml` ejecutan dos jobs:

1. `build-push`: construye y publica las imágenes de API y web en ECR con el tag SHA de 7
   caracteres del commit.
2. `deploy`: usa `.github/scripts/deploy-ecs-service.sh` para cada servicio:
   - toma la última revisión `ACTIVE` de la familia de task definition como plantilla;
   - reemplaza la imagen del contenedor por `registry/repositorio:<sha>`;
   - registra una nueva revisión de la task definition;
   - actualiza el servicio ECS junto con su load balancer (`containerPort` y target group; si cambia el puerto usa el target group `${ECS_SERVICE}-${puerto}`);
   - espera hasta 15 minutos a que el deployment quede `COMPLETED` con las tareas en estado
     `running`; si el circuit breaker marca el rollout como `FAILED`, falla el workflow y muestra
     los eventos del servicio.
3. Al finalizar el deploy, el job ejecuta `.github/scripts/smoke-test.sh`:
   - en staging obtiene el DNS del ALB con `aws elbv2 describe-load-balancers` y valida
     `GET /` y `GET /api/v1/setup/status`;
   - en prod el ALB solo acepta tráfico de CloudFront, así que ubica la distribución CloudFront
     cuyo origen es ese ALB y hace las mismas validaciones por HTTPS;
   - reintenta hasta ~2 minutos y falla el deploy si la web o la API no responden 200 con el
     contenido esperado. `/health` se valida en el target group; el listener público lo envía a
     la SPA web, por eso el smoke test usa el endpoint público de setup de la API.

Los tags son inmutables y nunca se usa `latest`. El `image_tag` que define Terraform queda como
valor de bootstrap para la creación inicial; las task definitions y los servicios tienen
`ignore_changes` para que Terraform no revierta las revisiones creadas por CI.

### 7. Rollback

El rollback normal todavía es manual y depende de la fase:

| Escenario | Acción actual |
|---|---|
| Imagen nueva con problemas | ECS circuit breaker hace rollback automático si el deployment falla; si hace falta, actualizar el servicio a una revisión anterior de la task definition (ver [`RUNBOOK.md`](../RUNBOOK.md#27-rollback)) |
| Servicio ECS inestable | Revisar task definition anterior y eventos del servicio; ver [`RUNBOOK.md`](../RUNBOOK.md) |
| Cambio de infraestructura fallido | Revisar el plan y el state; no ejecutar `destroy` automático |
| State bloqueado | Ver playbook de state lock en [`RUNBOOK.md`](../RUNBOOK.md) |

Terraform no tiene destroy automático en CI. `make tf-destroy-staging` y `tf-destroy-prod` siguen
siendo operaciones manuales y requieren autorización explícita.

## Workflows

| Archivo | Trigger | Función | Environment |
|---|---|---|---|
| `.github/workflows/backend.yml` | PR/push `develop`/`main`, paths de API | Lint + tests Go | — |
| `.github/workflows/frontend.yml` | PR/push `develop`/`main`, paths de web/lockfiles | Lint + type-check + build | — |
| `.github/workflows/branch-guard.yml` | PR a `main` | Verifica que venga de `develop` | — |
| `.github/workflows/deploy-staging.yml` | Push a `develop` o manual | Build + push a ECR staging + deploy ECS staging | `staging` |
| `.github/workflows/deploy-prod.yml` | Push a `main` o manual | Build + push a ECR prod + deploy ECS prod, con aprobación | `production` |
| `.github/workflows/terraform-plan.yml` | PR con cambios en `infra/terraform/**` o manual | Plan staging + prod sin apply | — |
| `.github/workflows/terraform-staging.yml` | Push a `develop` con cambios de infra o manual | Plan + apply de staging | `staging` |
| `.github/workflows/terraform-prod.yml` | Push a `main` con cambios de infra o manual | Plan + apply de prod, con aprobación | `production` |

Los workflows de app y Terraform se activan por paths distintos. No hay una cadena de dependencias
entre archivos de workflow.

## Configuración de GitHub

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="diagrams/deploy-github-config-dark.png">
  <img src="diagrams/deploy-github-config.png" alt="Configuración de GitHub: variables y secretos del repositorio, environments staging y production con sus reglas de aprobación, y workflows de deploy y Terraform que los consumen.">
</picture>

*Fuentes editables: [`diagrams/deploy-github-config.html`](diagrams/deploy-github-config.html) y
[`diagrams/deploy-github-config-dark.html`](diagrams/deploy-github-config-dark.html)
(Diagram Design).*

### Secrets, variables y environments

| Concepto | Qué es | Dónde se define | Uso recomendado |
|---|---|---|---|
| **Secret** | Valor cifrado y oculto en logs; no se puede leer desde la UI después de guardarlo | Repository, environment u organización | Access keys, contraseñas, tokens |
| **Variable** | Valor en texto plano, visible en workflows y logs | Repository, environment u organización | Región, account ID, nombre del proyecto, owner |
| **Environment** | Destino de despliegue con reglas de protección; puede tener sus propios secrets y variables | Configuración del repositorio | `staging` sin aprobación; `production` con reviewer |

Un job solo recibe las reglas y los valores de un environment si declara `environment:`. Los secrets
y variables de repositorio están disponibles para todos los jobs del repositorio.

### Inventario actual

**Secrets del repositorio:**

| Secret | Usuario IAM | Usado por |
|---|---|---|
| `AWS_ACCESS_KEY_ID` | `my-pets-ci` | `deploy-staging.yml`, `deploy-prod.yml` |
| `AWS_SECRET_ACCESS_KEY` | `my-pets-ci` | `deploy-staging.yml`, `deploy-prod.yml` |
| `AWS_REGION` | — | Workflows de deploy |
| `TF_AWS_ACCESS_KEY_ID` | `my-pets-tf-ci` | `terraform-plan`, `terraform-staging`, `terraform-prod` |
| `TF_AWS_SECRET_ACCESS_KEY` | `my-pets-tf-ci` | `terraform-plan`, `terraform-staging`, `terraform-prod` |

**Variables del repositorio:**

| Variable | Valor | Uso |
|---|---|---|
| `AWS_ACCOUNT_ID` | `537695480579` | Cuenta AWS y generación de `terraform.tfvars` |
| `TF_AWS_REGION` | `us-east-2` | Región de Terraform y AWS CLI |
| `TF_PROJECT_NAME` | `my-pets` | Prefijo de recursos |
| `TF_OWNER` | `afperdomo2` | Tags de Terraform |
| `TF_REPOSITORY` | `afperdomo2/my_pets_monorepo` | Tags de Terraform |
| `TF_ALARM_EMAILS` | `["alvarado0925@gmail.com"]` | JSON array de emails para SNS y Budgets |

**Environments:**

| Environment | Protección | Workflow |
|---|---|---|
| `staging` | Sin reviewer | `terraform-staging`, `deploy-staging` |
| `production` | Reviewer `afperdomo2`; solo ramas protegidas | `terraform-prod`, `deploy-prod` |

### Usuarios IAM

| Usuario | Uso | Secretos en GitHub |
|---|---|---|
| `my-pets-ci` | Build/push a ECR y deploy a ECS (registrar task definitions y actualizar servicios) | `AWS_ACCESS_KEY_ID` / `AWS_SECRET_ACCESS_KEY` |
| `my-pets-tf-ci` | `terraform plan` / `apply` de staging y prod | `TF_AWS_ACCESS_KEY_ID` / `TF_AWS_SECRET_ACCESS_KEY` |

Los usuarios son distintos a propósito por mínimo privilegio: el usuario de aplicación solo puede
publicar imágenes y actualizar servicios ECS, mientras que el de Terraform administra red, RDS,
IAM, state y observabilidad. Las policies de `my-pets-tf-ci` están separadas en
`my-pets-tf-ci-policy`, `my-pets-tf-ci-elb-policy` y `my-pets-tf-ci-observability-policy` para no
superar el límite de 6144 caracteres de IAM.

Las access keys están fuera del repositorio. La copia local de la clave de Terraform se guarda en
`/home/felipe/Descargas/my-pets-tf-ci-access-key.json` con permisos `600` y no debe commitearse ni
compartirse. El detalle de permisos, rotación y el equivalente en un entorno real (OIDC/Identity
Center/stack de bootstrap) está en [`aws/iam.md`](aws/iam.md).

### Cuándo mover un valor a environment

Usar secrets/variables de environment cuando un valor:

- debe existir solo para staging o solo para producción;
- necesita aprobación o una branch policy específica;
- se quiere separar del resto del repositorio.

Hoy los secrets están a nivel repositorio y los environments se usan para **protección de
deployment**. Se pueden migrar a environment más adelante sin cambiar los workflows, declarando
`environment.secrets` y `environment.variables` en GitHub.

## Terraform

### State y módulos

| Dato | Staging | Prod |
|---|---|---|
| Bucket | `afperdomo-my-pets-tfstate` | `afperdomo-my-pets-tfstate` |
| Key | `staging/terraform.tfstate` | `prod/terraform.tfstate` |
| Lock | `use_lockfile = true` | `use_lockfile = true` |
| Root module | `infra/terraform/environments/staging` | `infra/terraform/environments/prod` |

Módulos actuales: `ecr`, `network`, `rds`, `alb`, `ecs`, `observability` y `cloudfront`.

### Variables de Terraform

| Variable | Origen en CI | Descripción |
|---|---|---|
| `aws_region` | `vars.TF_AWS_REGION` | Región AWS |
| `aws_account_id` | `vars.AWS_ACCOUNT_ID` | Cuenta AWS |
| `project_name` | `vars.TF_PROJECT_NAME` | Prefijo de recursos |
| `environment` | Fijo por workflow | `staging` o `prod` |
| `owner` | `vars.TF_OWNER` | Tags |
| `repository` | `vars.TF_REPOSITORY` | Tags |
| `alarm_emails` | `vars.TF_ALARM_EMAILS` (JSON array) | Emails de SNS y presupuesto |
| `monthly_budget_usd` | Default `25` en prod | Límite mensual del presupuesto account-wide |

Los workflows generan `terraform.tfvars` en el runner. En local se copia
`terraform.tfvars.example` a `terraform.tfvars`; el archivo real está ignorado por Git.

### Observabilidad y presupuesto

- Cada entorno crea el topic SNS `my-pets-<env>-alarms` y suscribe los emails de `alarm_emails`.
  Hay que confirmar el correo de suscripción de SNS la primera vez.
- Dashboard de CloudWatch: `my-pets-staging` y `my-pets-prod` (consola CloudWatch → Dashboards).
- Alarmas: CPU/memoria de ECS, 5xx del ALB, hosts no saludables de los target groups y CPU/espacio
  libre de RDS. Todas publican en el topic SNS del entorno.
- Presupuesto mensual account-wide `my-pets-monthly-budget` de **$25 USD**, creado solo desde prod,
  con avisos al 50%, 80% y 100% real y 100% proyectado. Se configura con
  `monthly_budget_usd` (default `25`).
- Las variables de email viven en GitHub (`TF_ALARM_EMAILS`, JSON array) y en los
  `terraform.tfvars` reales ignorados por Git.

### Flujo Terraform en CI

| Workflow | Plan | Apply | Aprobación |
|---|---|---|---|
| `terraform-plan` | Staging y prod en PR | No | — |
| `terraform-staging` | Staging | Sí, después del plan | Environment `staging`, sin reviewer |
| `terraform-prod` | Prod | Sí, después del plan | Environment `production`, reviewer obligatorio |

Comandos manuales de referencia:

```bash
make tf-fmt
make tf-validate
make tf-plan-staging
make tf-apply-staging
```

`terraform-plan` usa `-lock=false` porque es solo lectura. Los apply usan el `tfplan` generado en el
mismo job. No se automatiza `destroy`.

## Variables de entorno de la aplicación

No confundir las variables de Terraform con las variables de runtime de la API:

| Variable | Local | Staging / Prod | Dónde vive |
|---|---|---|---|
| `DATABASE_URL` | `.env` local | Secreto `DATABASE_URL` | Secrets Manager |
| `JWT_SECRET` | `.env` local | Secreto de app | Secrets Manager |
| `GOOGLE_CLIENT_ID` | `.env` opcional | Secreto de app, vacío por ahora | Secrets Manager |
| `GOOGLE_CLIENT_SECRET` | `.env` opcional | Secreto de app, vacío por ahora | Secrets Manager |
| `PORT` | `8080` | `8080` | Task definition |
| `GIN_MODE` | `debug` | `release` | Task definition |
| `APP_URL` | `http://localhost:8080` | URL del ALB | Task definition |
| `FRONTEND_URL` | `http://localhost:3000` | URL del ALB | Task definition |
| `TF_AWS_*` | — | Solo CI | GitHub Secrets |
| `AWS_ACCOUNT_ID` | `.env`/CLI | Variable de GitHub | GitHub Variables |

En local la API puede leer `.env`. En AWS no se usa `.env`: ECS inyecta variables y secretos en el
contenedor al arrancar la tarea.

## Pendientes y próximos pasos

1. Aplicar y validar CloudFront y el endurecimiento de prod al recrear el entorno; al pasar a plan
   Paid, subir RDS de prod a `db.t4g.small`, backup de 7 días y evaluar Multi-AZ.
2. Completar credenciales de Google OAuth en `my-pets-<env>-app-secrets`.
3. Decidir si `terraform-plan` será required check o quedará informativo.

## Fuentes canónicas

| Tema | Documento |
|---|---|
| Ramas, PRs, checks y protección | [`github/workflows.md`](github/workflows.md) |
| Arquitectura local, staging y prod | [`architecture.md`](architecture.md) |
| Detalle de staging | [`architecture-staging.md`](architecture-staging.md) |
| Terraform: state, módulos y comandos | [`../infra/terraform/README.md`](../infra/terraform/README.md) |
| Terraform staging | [`../infra/terraform/environments/staging/README.md`](../infra/terraform/environments/staging/README.md) |
| Terraform prod | [`../infra/terraform/environments/prod/README.md`](../infra/terraform/environments/prod/README.md) |
| Operación e incidentes | [`../RUNBOOK.md`](../RUNBOOK.md) |
| Contribución | [`../CONTRIBUTING.md`](../CONTRIBUTING.md) |
| Estilo de diagramas | [`diagrams/style.md`](diagrams/style.md) |
