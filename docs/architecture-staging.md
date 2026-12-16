# Arquitectura detallada de staging

Documento complementario de [`architecture.md`](architecture.md). Explica en detalle los recursos
Terraform, los datos de configuración y los flujos del entorno **staging** en AWS (`us-east-2`,
cuenta `537695480579`). El pipeline global de despliegue está en [`deploy.md`](deploy.md).

> **Estado actual (diciembre 2026)**
>
> - **Aplicado en AWS:** 2.4 Red, 2.5 RDS PostgreSQL + Secrets Manager y 2.6 ALB + ECS Fargate
>   + CloudWatch Logs + secreto de aplicación.
> - **Prod:** infraestructura base aplicada en AWS; ver [`deploy.md`](deploy.md) y
>   [`../infra/terraform/environments/prod/README.md`](../infra/terraform/environments/prod/README.md).

## Diagrama detallado

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="diagrams/architecture-staging-detail-dark.png">
  <img src="diagrams/architecture-staging-detail.png" alt="Detalle de staging: AWS Cloud us-east-2 con VPC 10.20.0.0/16 en 2 AZ; subred pública con ALB HTTP y NAT Gateway; subred privada con ECS Fargate web/api y RDS PostgreSQL; Internet Gateway, VPC Endpoint S3, ECR, Secrets Manager, roles IAM de ECS, bloque punteado de observabilidad y costos (CloudWatch logs · alarmas · dashboard → SNS → email) y GitHub Actions publicando imágenes en ECR.">
</picture>

*Fuente editable: [`diagrams/architecture-staging-detail.html`](diagrams/architecture-staging-detail.html)
(stack-diagram, tema claro/oscuro).*

El diagrama de topología usa **stack-diagram**; los flujos siguientes se ilustran con **Diagram
Design** (secuencia, flujograma y proceso).

## Flujos

### 1. Usuario → frontend web

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="diagrams/staging-flow-web-dark.png">
  <img src="diagrams/staging-flow-web.png" alt="Secuencia del flujo 1: Navegador → Internet Gateway → ALB → Fargate web (nginx); petición GET / y respuesta HTTP 200 con la SPA Vue.">
</picture>

*Fuentes editables: [`diagrams/staging-flow-web.html`](diagrams/staging-flow-web.html) y
[`diagrams/staging-flow-web-dark.html`](diagrams/staging-flow-web-dark.html) (Diagram Design).*

- El ALB escucha en el puerto 80 y su acción por defecto reenvía al target group `web`.
- El target group valida salud con `GET /` (HTTP 200).
- nginx sirve la SPA de Vue y aplica fallback a `index.html` para las rutas del frontend.
- El contenedor web escucha en el puerto 8080 y solo es accesible desde el security group `alb`.

### 2. Usuario → API → RDS

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="diagrams/staging-flow-api-dark.png">
  <img src="diagrams/staging-flow-api.png" alt="Secuencia del flujo 2: Navegador → Internet Gateway → ALB → Fargate api (Go/Gin) → Amazon RDS (PostgreSQL :5432), con respuesta JSON de la API.">
</picture>

*Fuentes editables: [`diagrams/staging-flow-api.html`](diagrams/staging-flow-api.html) y
[`diagrams/staging-flow-api-dark.html`](diagrams/staging-flow-api-dark.html) (Diagram Design).*

- La regla `/api/*` del ALB tiene prioridad 10 y apunta al target group `api`.
- El target group valida salud con `GET /health` (HTTP 200).
- La API obtiene `DATABASE_URL` desde Secrets Manager; la conexión a RDS usa SSL (`sslmode=require`).
- La API ejecuta `AutoMigrate` de GORM al iniciar y crea/actualiza las tablas.
- RDS solo acepta conexiones desde el security group `ecs`.

### 3. Arranque de una tarea Fargate

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="diagrams/staging-flow-task-startup-dark.png">
  <img src="diagrams/staging-flow-task-startup.png" alt="Flujo 3 en cuatro etapas: Execution Role descarga la imagen desde ECR, lee secretos en Secrets Manager, ECS inicia la tarea Fargate con secretos inyectados y la tarea envía logs a CloudWatch.">
</picture>

*Fuentes editables: [`diagrams/staging-flow-task-startup.html`](diagrams/staging-flow-task-startup.html) y
[`diagrams/staging-flow-task-startup-dark.html`](diagrams/staging-flow-task-startup-dark.html) (Diagram Design).*

- El **execution role** (`my-pets-staging-ecs-execution`) es usado por el agente de ECS antes de
  iniciar el contenedor. Tiene `AmazonECSTaskExecutionRolePolicy` (ECR + CloudWatch Logs) y
  `secretsmanager:GetSecretValue` sobre los dos secretos de staging.
- El **task role** (`my-pets-staging-ecs-task`) lo asume la aplicación dentro del contenedor. Por
  ahora no tiene permisos adicionales.
- Las tareas corren en subredes privadas con `assign_public_ip = false`; no son accesibles desde
  internet.

### 4. Salida a internet de las tareas (egress)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="diagrams/staging-flow-egress-dark.png">
  <img src="diagrams/staging-flow-egress.png" alt="Flujograma de los flujos 4 y 5: el tráfico saliente de Fargate va a S3 por la route table privada hacia el VPC Endpoint, o sale por NAT Gateway e Internet Gateway hacia endpoints públicos de AWS e internet.">
</picture>

*Fuentes editables: [`diagrams/staging-flow-egress.html`](diagrams/staging-flow-egress.html) y
[`diagrams/staging-flow-egress-dark.html`](diagrams/staging-flow-egress-dark.html) (Diagram Design).*

- El NAT Gateway es la única salida a internet de las tareas privadas. Su IP pública es la Elastic
  IP `13.58.115.115`.
- El security group `ecs` permite salida TCP 443 a `0.0.0.0/0`, DNS TCP/UDP 53 y TCP 5432 hacia
  RDS.
- No se necesita abrir puertos de entrada en Fargate: el tráfico de retorno entra por la misma
  conexión establecida.

### 5. Tráfico a S3 por Gateway Endpoint

La rama izquierda del diagrama de la sección 4 muestra este flujo: el prefijo S3 de la route
table privada envía el tráfico al VPC Endpoint sin pasar por el NAT Gateway.

- La route table privada tiene una ruta específica para el prefijo de S3 que apunta al VPC
  Endpoint, por lo que ese tráfico no sale por el NAT Gateway.
- Se usa, entre otros, para las capas de imágenes de ECR (almacenadas en S3) y reduce el tráfico
  procesado por NAT.
- El endpoint es de tipo Gateway y está asociado solo a la route table privada.

### 6. GitHub Actions → ECR y ECS (CI/CD)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="diagrams/github-actions-staging-dark.png">
  <img src="diagrams/github-actions-staging.png" alt="Flujo de GitHub Actions de staging: push a develop dispara deploy-staging.yml, que se autentica con el usuario IAM my-pets-ci, publica imágenes de API y web en ECR con tag SHA y actualiza task definitions y servicios ECS; los checks de PR corren backend, frontend y branch guard.">
</picture>

*Fuentes editables: [`diagrams/github-actions-staging.html`](diagrams/github-actions-staging.html) y
[`diagrams/github-actions-staging-dark.html`](diagrams/github-actions-staging-dark.html)
(Diagram Design, perfil `my-pets`).*

Puntos clave del workflow:

- `on.push.branches: [develop]` con filtros de `paths` (incluye el script de deploy ECS), más
  `workflow_dispatch` manual.
- `permissions: contents: read`.
- `concurrency` con `cancel-in-progress: false` por rama para no interrumpir un deployment en
  curso.
- Usa `apps/api/Dockerfile.aws` y `apps/web/Dockerfile.prod`.
- Publica imágenes con tag de 7 caracteres del SHA del commit, nunca `latest` (repos
  `IMMUTABLE`).
- El job `deploy` usa `.github/scripts/deploy-ecs-service.sh` para registrar una nueva revisión de
  task definition con la imagen del SHA, actualizar los servicios ECS y esperar a que el rollout
  quede `COMPLETED`. Si el circuit breaker marca el deployment como `FAILED`, el workflow falla y
  muestra los eventos del servicio.
- En Terraform, las task definitions y servicios ECS tienen `ignore_changes` en
  `container_definitions` y `task_definition` para que el CI pueda publicar nuevas revisiones sin
  que Terraform las revierta. El `image_tag` de Terraform es el valor inicial de bootstrap.

Checks de PR (antes de mergear):

| Workflow | Se ejecuta | Qué valida |
|---|---|---|
| `backend.yml` | PR a `develop`/`main`; push con cambios en `apps/api/**` | `go vet ./...` y `go test ./... -count=1` |
| `frontend.yml` | PR a `develop`/`main`; push con cambios en `apps/web/**` o lockfiles | `pnpm lint`, `type-check` y `build` |
| `branch-guard.yml` | PR a `main` | `only-from-develop`: el origen debe ser `develop` |

### 7. Flujo de Terraform

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="diagrams/staging-flow-terraform-dark.png">
  <img src="diagrams/staging-flow-terraform.png" alt="Flujo 7 de Terraform: el operador ejecuta plan y apply desde su máquina con credenciales locales; Terraform CLI lee y escribe el state en S3 con lockfile y llama a las APIs de AWS en us-east-2.">
</picture>

*Fuentes editables: [`diagrams/staging-flow-terraform.html`](diagrams/staging-flow-terraform.html) y
[`diagrams/staging-flow-terraform-dark.html`](diagrams/staging-flow-terraform-dark.html) (Diagram Design).*

- Terraform **no se ejecuta desde GitHub Actions**. El apply de staging se hace manualmente desde
  la máquina del operador con credenciales de AWS.
- El usuario `my-pets-ci` de GitHub Actions solo se usa para el workflow de build/push a ECR.
- El state está cifrado en S3 con SSE-S3 y versioning; contiene valores sensibles (por ejemplo la
  contraseña de RDS generada por `random_password`), por lo que se trata como secreto.

Comandos habituales desde la raíz:

```bash
make tf-fmt
make tf-validate
make tf-plan-staging
make tf-apply-staging
make tf-destroy-staging
```

## Inventario de recursos de staging

### Red (`module.network`)

#### VPC y subredes

| Recurso | Nombre / ID | CIDR | AZ | Detalle |
|---|---|---|---|---|
| VPC | `my-pets-staging-vpc` · `vpc-009e36becde321c1e` | `10.20.0.0/16` | — | DNS support y hostnames habilitados |
| Subred pública 1 | `my-pets-staging-public-1` · `subnet-02e0210a898be7867` | `10.20.0.0/24` | `us-east-2a` | IP pública al lanzar |
| Subred pública 2 | `my-pets-staging-public-2` · `subnet-0b48135a02c8a8632` | `10.20.1.0/24` | `us-east-2b` | IP pública al lanzar |
| Subred privada 1 | `my-pets-staging-private-1` · `subnet-0bbada88c632fca9a` | `10.20.10.0/24` | `us-east-2a` | Sin IP pública |
| Subred privada 2 | `my-pets-staging-private-2` · `subnet-00fb0bb53f27d5651` | `10.20.11.0/24` | `us-east-2b` | Sin IP pública |

#### Gateways, rutas y endpoint

| Recurso | Nombre / ID | Configuración |
|---|---|---|
| Internet Gateway | `my-pets-staging-igw` · `igw-0900e3631844bd49e` | Asociado a la VPC |
| NAT Gateway | `my-pets-staging-nat` · `nat-08dda4673cbc0b7e2` | En subred pública 1 (`us-east-2a`) |
| Elastic IP del NAT | `my-pets-staging-nat` | IP pública `13.58.115.115` |
| Route table pública | `my-pets-staging-public` · `rtb-01da9107932a979c8` | `10.20.0.0/16` local; `0.0.0.0/0` → IGW |
| Route table privada | `my-pets-staging-private` · `rtb-0d41521fb96b706a6` | `10.20.0.0/16` local; `0.0.0.0/0` → NAT; prefijo S3 `pl-7ba54012` → VPC Endpoint |
| S3 Gateway Endpoint | `my-pets-staging-s3` · `vpce-039c2fede3dd6240f` | Servicio `com.amazonaws.us-east-2.s3`, tipo Gateway, asociado a la route table privada |

#### Security groups

| SG | ID | Inbound | Outbound |
|---|---|---|---|
| `my-pets-staging-alb` | `sg-09f0ed054f0cf7d3a` | TCP 80 desde `0.0.0.0/0` | TCP 80 hacia SG `ecs`; TCP 8080 hacia SG `ecs` |
| `my-pets-staging-ecs` | `sg-0b2dacefedb087fee` | TCP 80 desde SG `alb`; TCP 8080 desde SG `alb` | TCP 443 a `0.0.0.0/0`; TCP 5432 hacia SG `rds`; UDP 53 a `0.0.0.0/0`; TCP 53 a `0.0.0.0/0` |
| `my-pets-staging-rds` | `sg-00e3fd58d5e882edc` | TCP 5432 desde SG `ecs` | Sin reglas de salida |

Las reglas se definen con recursos independientes (`aws_vpc_security_group_ingress_rule` y
`aws_vpc_security_group_egress_rule`) para evitar dependencias circulares entre ALB, ECS y RDS.

### Cómputo y balanceador (`module.alb` + `module.ecs`)

#### ALB

| Recurso | Valor |
|---|---|
| ALB | Nombre `my-pets-staging`; tipo `application`; internet-facing; subredes públicas 1 y 2; SG `alb`; `deletion_protection = false` |
| Listener | HTTP `:80`; acción por defecto → target group `web` |
| Regla | Prioridad 10: path `/api/*` → target group `api` |
| Target group web | `my-pets-staging-web-8080`; puerto 8080; protocolo HTTP; `target_type = ip`; health check `/` (200, intervalo 30s, timeout 5s) |
| Target group api | `my-pets-staging-api`; puerto 8080; protocolo HTTP; `target_type = ip`; health check `/health` (200, intervalo 30s, timeout 5s) |

#### ECS Fargate

| Recurso | Valor |
|---|---|
| Cluster | `my-pets-staging` |
| Servicio API | `my-pets-staging-api`; `desired_count = 1`; launch type `FARGATE` |
| Servicio web | `my-pets-staging-web`; `desired_count = 1`; launch type `FARGATE` |
| Red de tareas | Subredes privadas 1 y 2; SG `ecs`; `assign_public_ip = false` |
| CPU / memoria | `256` CPU / `512` MB por tarea |
| Deployment | Circuit breaker con rollback; mínimo saludable 100%, máximo 200%; grace period health check 60s |
| Imagen API | `537695480579.dkr.ecr.us-east-2.amazonaws.com/my-pets-staging-api:a17c624` |
| Imagen web | `537695480579.dkr.ecr.us-east-2.amazonaws.com/my-pets-staging-web:a17c624` |
| Task definition API | Familia `my-pets-staging-api`; contenedor `api` puerto 8080 |
| Task definition web | Familia `my-pets-staging-web`; contenedor `web` puerto 8080, `readonlyRootFilesystem = true` |
| Log groups | `/ecs/my-pets-staging-api` y `/ecs/my-pets-staging-web`, retención 7 días |

Variables y secretos de la tarea API:

| Variable | Valor / origen |
|---|---|
| `PORT` | `8080` |
| `GIN_MODE` | `release` |
| `APP_URL` | `http://<alb-dns>` |
| `FRONTEND_URL` | `http://<alb-dns>` |
| `DATABASE_URL` | Secreto `my-pets-staging-database-url` |
| `JWT_SECRET` | Secreto `my-pets-staging-app-secrets`, clave `JWT_SECRET` |
| `GOOGLE_CLIENT_ID` | Secreto `my-pets-staging-app-secrets`, clave `GOOGLE_CLIENT_ID` (vacío por ahora) |
| `GOOGLE_CLIENT_SECRET` | Secreto `my-pets-staging-app-secrets`, clave `GOOGLE_CLIENT_SECRET` (vacío por ahora) |

La tarea web solo expone el puerto 8080, corre sin root con filesystem de solo lectura y no necesita
variables de entorno.

### Datos y secretos (`module.rds` + `module.ecs`)

#### Amazon RDS

| Dato | Valor |
|---|---|
| Recurso Terraform | `module.rds.aws_db_instance.this` |
| Identifier | `my-pets-staging-postgres` |
| ID de instancia | `db-3ZAXSVN2CIS6UMDTCIECAZHSJM` |
| Estado | `available` |
| Motor / versión | PostgreSQL `16.13` |
| Clase | `db.t4g.micro` |
| Almacenamiento | 20 GB `gp3`, cifrado (`storage_encrypted = true`) |
| Endpoint | `my-pets-staging-postgres.c302kws84cp8.us-east-2.rds.amazonaws.com:5432` |
| Base de datos | `my_pets` |
| Usuario maestro | `my_pets_admin` |
| Acceso público | `false` |
| Multi-AZ | `false` |
| DB subnet group | `my-pets-staging-db` (2 subredes privadas) |
| Security group | `rds` · `sg-00e3fd58d5e882edc` |
| Backup retention | 1 día |
| Deletion protection | `false` |
| Skip final snapshot | `true` |
| Apply immediately | `true` |
| Logs exportados | `postgresql`, `upgrade` |

La contraseña maestra se genera con `random_password` (32 caracteres alfanuméricos) y se guarda
dentro del `DATABASE_URL` en Secrets Manager; no está en `tfvars` ni en outputs. El valor queda en
el state remoto cifrado de Terraform.

#### Secrets Manager

| Secreto | Nombre base | Contenido | Notas |
|---|---|---|---|
| URL de base de datos | `my-pets-staging-database-url` | `DATABASE_URL` en texto DSN: `host=... port=5432 user=... password=... dbname=my_pets sslmode=require` | Creado en 2.5; recovery window `0` en staging. AWS agrega sufijo aleatorio al nombre/ARN |
| Secretos de app | `my-pets-staging-app-secrets` | JSON con `JWT_SECRET` (generado, 64 caracteres), `GOOGLE_CLIENT_ID` y `GOOGLE_CLIENT_SECRET` (vacíos) | Creado en 2.6; `ignore_changes` en `secret_string` para completar Google OAuth después sin que Terraform lo pise |

### ECR

| Repositorio | URL | Tag inicial | Configuración |
|---|---|---|---|
| `my-pets-staging-api` | `537695480579.dkr.ecr.us-east-2.amazonaws.com/my-pets-staging-api` | `a17c624` | Tags `IMMUTABLE`, scan on push, cifrado AES256, lifecycle: untagged 7 días, máximo 10 imágenes |
| `my-pets-staging-web` | `537695480579.dkr.ecr.us-east-2.amazonaws.com/my-pets-staging-web` | `a17c624` | Igual que API |

### IAM

#### Usuario CI `my-pets-ci` (creado en 2.2, fuera de Terraform)

- Acceso mediante access keys guardadas en GitHub Secrets (`AWS_ACCESS_KEY_ID`,
  `AWS_SECRET_ACCESS_KEY`, `AWS_REGION`); no se usa OIDC.
- Policy `my-pets-ci-policy` (versión v2) acotada a:
  - ECR: autenticación, push y pull de imágenes en los 4 repositorios (`staging` y `prod`, API y
    web).
  - ECS: registrar y describir task definitions; describir y actualizar los servicios
    `my-pets-staging-api`, `my-pets-staging-web`, `my-pets-prod-api` y `my-pets-prod-web` en sus
    clusters.
  - `iam:PassRole` solo sobre los 4 roles ECS (`staging`/`prod`, execution/task) con condición
    `iam:PassedToService = ecs-tasks.amazonaws.com`.
  - Logs: lectura de log streams/eventos en `/ecs/my-pets-*`.
  - `sts:GetCallerIdentity`.
- Se usa en los workflows de deploy para publicar en ECR y actualizar task definitions y servicios
  ECS.

#### Roles de ECS (creados por `module.ecs`)

| Rol | Trust | Permisos | Uso |
|---|---|---|---|
| `my-pets-staging-ecs-execution` | `ecs-tasks.amazonaws.com` | `AmazonECSTaskExecutionRolePolicy` + `secretsmanager:GetSecretValue` sobre el secreto de RDS y el de app | Agente de ECS: pull de ECR, logs a CloudWatch, lectura de secretos |
| `my-pets-staging-ecs-task` | `ecs-tasks.amazonaws.com` | Sin políticas adicionales | Rol de la aplicación dentro del contenedor; la API no llama APIs de AWS directamente |

Los nombres de cluster, servicios y roles coinciden con los permisos ya otorgados a `my-pets-ci`,
por lo que no hace falta modificar el usuario de CI para 2.6.

### Observabilidad

| Recurso | Detalle |
|---|---|
| Log group API | `/ecs/my-pets-staging-api` · retención 7 días (creado en 2.6) |
| Log group web | `/ecs/my-pets-staging-web` · retención 7 días (creado en 2.6) |
| Driver de logs | `awslogs` desde las task definitions, prefijos `api` y `web` |
| RDS logs | Exportación de `postgresql` y `upgrade` a CloudWatch Logs |
| ALB access logs | No habilitados por ahora |
| Topic SNS | `my-pets-staging-alarms` con una suscripción por cada email de `alarm_emails` |
| Alarmas | CPU/memoria ECS (API/web), 5xx ELB/target del ALB, hosts no saludables de API/web, CPU y espacio libre de RDS |
| Dashboard | `my-pets-staging` con widgets de ALB, ECS y RDS |
| Presupuesto | No en staging: el presupuesto account-wide `my-pets-monthly-budget` se crea solo en prod |

## Terraform

### Root module de staging

| Dato | Valor |
|---|---|
| Directorio | `infra/terraform/environments/staging` |
| Providers | `hashicorp/aws ~> 6.0`, `hashicorp/random ~> 3.7` |
| Región | `us-east-2` (validada; el SCP bloquea otras regiones) |
| Cuenta | `537695480579` (`allowed_account_ids`) |
| Backend | S3 `afperdomo-my-pets-tfstate`, key `staging/terraform.tfstate`, `encrypt = true`, `use_lockfile = true` |
| Tags comunes | `Project=my-pets`, `Environment=staging`, `ManagedBy=terraform`, `Owner=afperdomo2`, `Repository=afperdomo2/my_pets_monorepo` |
| Variables (`tfvars`) | `aws_region`, `aws_account_id`, `project_name`, `environment`, `owner`, `repository`, `alarm_emails`; el `terraform.tfvars` real está ignorado por git |

### Módulos

| Módulo | Subfase | Recursos |
|---|---|---|
| `ecr` | 2.3 | Repositorios ECR, lifecycle policy, scan on push, tags inmutables |
| `network` | 2.4 | VPC, 2 subredes públicas, 2 privadas, IGW, NAT + EIP, route tables, S3 Gateway Endpoint, SGs `alb`, `ecs`, `rds` |
| `rds` | 2.5 | DB subnet group, `random_password`, RDS PostgreSQL 16, secreto `DATABASE_URL` |
| `alb` | 2.6 | ALB, target groups web (`-web-8080`)/api, listener HTTP :80, regla `/api/*` |
| `ecs` | 2.6 | Cluster, roles IAM, secreto de app, log groups, task definitions y servicios Fargate |
| `observability` | 2.7 | Topic SNS, suscripciones de email, alarmas CloudWatch y dashboard (el presupuesto se crea en prod) |

Detalle de cada módulo en [`infra/terraform/modules/`](../infra/terraform/modules/) y comandos en
[`infra/terraform/README.md`](../infra/terraform/README.md).

### Outputs principales de staging

Además de los IDs de red y RDS, el root module expone:

- `alb_arn`, `alb_dns_name`, `alb_zone_id`, `api_url`, `frontend_url` (2.6, al aplicar)
- `ecs_cluster_name`, `ecs_cluster_arn`, `ecs_api_service_name`, `ecs_web_service_name` (2.6, al aplicar)
- `ecs_api_log_group_name`, `ecs_web_log_group_name` (2.6, al aplicar)
- `app_secret_arn`, `app_secret_name` (2.6, al aplicar)
- `alarm_topic_arn`, `alarm_topic_name`, `cloudwatch_dashboard_name`, `alarm_names`, `budget_name` (2.7; `budget_name` es null en staging)
- `db_instance_id`, `db_address`, `db_endpoint`, `db_port`, `db_name`, `db_username`,
  `db_secret_arn`, `db_secret_name`, `db_subnet_group_name`
- `vpc_id`, `vpc_cidr`, `public_subnet_ids`, `private_subnet_ids`, `alb_security_group_id`,
  `ecs_security_group_id`, `rds_security_group_id`, `nat_gateway_id`, `nat_gateway_public_ip`,
  `s3_endpoint_id`, `availability_zones`
- `ecr_api_repository_url`, `ecr_web_repository_url`, `ecr_api_repository_arn`,
  `ecr_web_repository_arn`

## Decisiones de diseño de staging

- **Un solo NAT Gateway** en la subred pública 1: reduce costo y es aceptable para staging; es un
  punto único de falla.
- **RDS single-AZ** en staging para ahorrar costo; en prod se evalúa Multi-AZ en la Fase 5.
- **Sin CloudFront ni HTTPS en staging**: el ALB recibe HTTP directo; CloudFront HTTPS se usa solo
  en prod (Fase 5).
- **Tareas privadas sin IP pública**: todo ingreso pasa por el ALB y la salida a internet por NAT.
- **Imágenes por SHA inmutable**: nunca `latest`; el tag `a17c624` es la imagen inicial desplegada en staging.
- **Terraform crea la base de ECS; CI actualiza el deploy**: los `ignore_changes` en task
  definitions y servicios permiten que el workflow registre nuevas revisiones sin que Terraform las
  revierta.
- **Google OAuth vacío por ahora**: `GOOGLE_CLIENT_ID` y `GOOGLE_CLIENT_SECRET` quedan vacíos en
  Secrets Manager; el login local funciona y se completan cuando estén las credenciales.

## Próximos pasos

1. Validar el deploy automático a ECS en staging con las imágenes publicadas por CI.
2. Aplicar y validar prod con CloudFront (Fase 5); al pasar a plan Paid, subir RDS de prod a
   `db.t4g.small`, backup de 7 días y evaluar Multi-AZ.

Volver al resumen de entornos: [`architecture.md`](architecture.md).
