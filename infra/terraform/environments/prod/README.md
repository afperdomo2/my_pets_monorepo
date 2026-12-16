# Terraform — prod

Entorno de producción de My Pets. Se despliega desde `main` con promoción desde `develop`.

> **Alcance actual (Fase 5):** provider, backend remoto, tags, ECR, red, RDS PostgreSQL 16 con su
> secreto `DATABASE_URL`, ALB HTTP restringido a CloudFront, CloudFront HTTPS con dominio por
> defecto, cluster ECS Fargate (api + web), secretos de aplicación, CloudWatch Logs, alarmas,
> dashboard, topic SNS, suscripciones de email y presupuesto mensual de AWS Budgets.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../../../../docs/diagrams/architecture-prod-detail-dark.png">
  <img src="../../../../docs/diagrams/architecture-prod-detail.png" alt="Detalle de prod: usuario → CloudFront HTTPS → ALB HTTP origin en subred pública con NAT Gateway; subred privada con ECS Fargate web/api (2 tareas cada uno) y RDS PostgreSQL; Internet Gateway, VPC Endpoint S3, ECR, Secrets Manager, Google OAuth (login externo vía NAT 443), CloudWatch Logs, roles IAM de ECS y GitHub Actions publicando imágenes en ECR.">
</picture>

Más entornos y la comparación completa: [`docs/architecture.md`](../../../../docs/architecture.md).

## State remoto

| Dato | Valor |
|---|---|
| Bucket | `afperdomo-my-pets-tfstate` |
| Key | `prod/terraform.tfstate` |
| Región | `us-east-2` |
| Cifrado | SSE-S3 (`AES256`) |
| Lock | `use_lockfile = true` |

El bucket se crea una sola vez con el bootstrap:

```bash
cd infra/terraform/bootstrap/state
cp terraform.tfvars.example terraform.tfvars
terraform init && terraform apply
```

## Red

| Recurso | Valor |
|---|---|
| VPC | `10.30.0.0/16` (`my-pets-prod-vpc`) |
| Zonas | `us-east-2a`, `us-east-2b` |
| Subredes públicas | `10.30.0.0/24`, `10.30.1.0/24` |
| Subredes privadas | `10.30.10.0/24`, `10.30.11.0/24` |
| NAT Gateway | 1 en subred pública, con Elastic IP |
| S3 Gateway Endpoint | Adjunto a la route table privada |
| Security groups | `alb`, `ecs`, `rds` |

Reglas principales:

- `alb`: TCP 80 solo desde el prefix list `com.amazonaws.global.cloudfront.origin-facing`; salida
  TCP 80/8080 hacia `ecs`.
- `ecs`: entrada TCP 80/8080 desde `alb`; salida TCP 443 a internet (vía NAT), TCP 5432 hacia
  `rds` y DNS TCP/UDP 53.
- `rds`: entrada TCP 5432 desde `ecs`; sin salida.

## Base de datos

| Recurso | Valor |
|---|---|
| Motor | PostgreSQL 16 |
| Identifier | `my-pets-prod-postgres` |
| Instancia | `db.t4g.micro` |
| Almacenamiento | 20 GB gp3 cifrado |
| Red | 2 subredes privadas + SG `rds` (solo ECS :5432) |
| Base de datos | `my_pets` |
| Backup retention | 1 día |
| `deletion_protection` | `true` |
| `skip_final_snapshot` | `false` (snapshot final `my-pets-prod-final`) |
| Secreto | `my-pets-prod-database-url` en Secrets Manager (`DATABASE_URL` con `sslmode=require`) |

> **Plan Free de AWS:** RDS solo admite `db.t4g.micro` single-AZ y backups de 1 día. Al pasar la
> cuenta a plan Paid, cambiar `instance_class` a `db.t4g.small` y `backup_retention_period` a `7`.

La contraseña maestra se genera con `random_password` y no se escribe en `tfvars`; el secreto se
consume desde ECS. El valor queda en el state remoto cifrado; tratalo como sensible.

## Cómputo y ALB

| Recurso | Valor |
|---|---|
| ALB | HTTP :80 en subredes públicas, acepta solo tráfico de CloudFront; `/` → web, `/api/*` → api |
| CloudFront | HTTPS con dominio por defecto; origen HTTP al ALB; sin caché; reenvía cookies, headers y query strings salvo `Host`; headers de seguridad |
| Cluster ECS | `my-pets-prod` |
| Servicios ECS | `my-pets-prod-api` y `my-pets-prod-web` |
| Plataforma | Fargate en subredes privadas, sin IP pública |
| Imagen inicial | tag `a17c624` (API y web) |
| CPU/memoria | `512` / `1024` MB por tarea |
| `desired_count` | `2` tareas por servicio |
| Task role / Execution role | `my-pets-prod-ecs-task` / `my-pets-prod-ecs-execution` |
| Log groups | `/ecs/my-pets-prod-api` y `/ecs/my-pets-prod-web` (30 días) |
| Secreto de app | `my-pets-prod-app-secrets` con `JWT_SECRET`, `GOOGLE_CLIENT_ID` y `GOOGLE_CLIENT_SECRET` |

`GOOGLE_CLIENT_ID` y `GOOGLE_CLIENT_SECRET` se crean vacíos; se pueden completar más adelante en
Secrets Manager. El `JWT_SECRET` se genera automáticamente. Las task definitions usan imágenes por
tag SHA inmutable, nunca `latest`. `APP_URL` y `FRONTEND_URL` usan el dominio HTTPS de CloudFront.

Los servicios ECS se crean con Terraform; cada merge a `main` publica nuevas imágenes en ECR y
actualiza automáticamente la task definition y el servicio ECS con el SHA del commit, con
aprobación del environment `production` (ver [`docs/deploy.md`](../../../../docs/deploy.md)).

## Observabilidad y presupuesto

| Recurso | Valor |
|---|---|
| Topic SNS | `my-pets-prod-alarms` |
| Suscripciones | Una por cada email de `alarm_emails` (requiere confirmar el correo) |
| Alarmas | CPU/memoria ECS, 5xx ALB, hosts no saludables y CPU/espacio libre RDS |
| Dashboard | `my-pets-prod` en CloudWatch → Dashboards |
| Presupuesto | `my-pets-monthly-budget`, account-wide, `monthly_budget_usd = 25` por defecto |
| Notificaciones | 50%, 80% y 100% real; 100% proyectado |

El presupuesto es account-wide: se crea una sola vez desde prod (`create_budget = true`) y staging
no lo duplica. Al pasar a plan Paid se puede ajustar `monthly_budget_usd` o filtrar por tag.

## Variables

| Variable | Tipo | Default | Valor en prod | Descripción |
|---|---|---|---|---|
| `aws_region` | string | `us-east-2` | `us-east-2` | Región AWS; el SCP solo permite `us-east-2` |
| `aws_account_id` | string | — (obligatorio) | definido en `terraform.tfvars` | Cuenta AWS usada por `allowed_account_ids` |
| `project_name` | string | `my-pets` | `my-pets` | Prefijo de recursos y tags |
| `environment` | string | — | `prod` | Entorno; solo `staging` o `prod` |
| `owner` | string | `afperdomo2` | `afperdomo2` | Owner para tags |
| `repository` | string | `afperdomo2/my_pets_monorepo` | igual | Repositorio de origen para tags |
| `alarm_emails` | list(string) | `[]` | email real en `terraform.tfvars` | Emails suscriptos a SNS y al presupuesto |
| `monthly_budget_usd` | number | `25` | `25` | Límite mensual account-wide en USD |

`terraform.tfvars` está **ignorado por git**. Se versiona solo `terraform.tfvars.example`:

```bash
cp terraform.tfvars.example terraform.tfvars
```

## Uso

```bash
cd infra/terraform/environments/prod
cp terraform.tfvars.example terraform.tfvars
eval "$(aws configure export-credentials --format env)"

terraform init
terraform fmt -recursive
terraform validate
terraform plan -out=tfplan
terraform show tfplan
terraform apply tfplan
```

Desde la raíz también existen:

```bash
make tf-plan-prod
make tf-apply-prod
make tf-destroy-prod
make tf-validate
```

## Destruir prod

> ⚠️ **No recomendado en un entorno real.** En este proyecto de práctica se permite, pero con
> snapshot final de RDS y revisión previa del plan.

```bash
cd infra/terraform/environments/prod
terraform plan -destroy
terraform destroy
```

RDS tiene `deletion_protection = true` y snapshot final; para destruir habrá que desactivar la
protección primero. El ALB tiene `deletion_protection = true`; habrá que desactivarla para destruir
prod. CloudFront se destruye con el resto del stack; el security group del ALB volverá a abrirse
solo si se elimina la restricción al prefix list.

## Recursos previstos

| Subfase | Recursos |
|---|---|
| 2.2 | Usuario IAM `my-pets-ci` y permisos de CI (manual) |
| 2.3 | ECR `my-pets-prod-api` y `my-pets-prod-web` ✅ |
| 2.4 | VPC, subredes, NAT Gateway, S3 Gateway Endpoint, security groups ✅ |
| 2.5 | RDS PostgreSQL, Secrets Manager ✅ |
| 2.6 | ECS Fargate, ALB, CloudWatch Logs ✅ |
| 2.7 | SNS, alarmas CloudWatch, dashboard y presupuesto mensual ✅ |
| 5 | CloudFront, endurecimiento de ALB/red y cookies HTTPS ✅; `db.t4g.small`, backup de 7 días y Multi-AZ al pasar a plan Paid |

El detalle de state, credenciales y convenciones está en
[`../../README.md`](../../README.md).
