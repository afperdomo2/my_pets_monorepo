# Terraform — staging

Entorno de integración de My Pets. Se despliega desde `develop` y se puede destruir después de
probar para ahorrar crédito.

> **Alcance actual (2.7):** provider, backend remoto, tags, ECR, red, RDS PostgreSQL 16 con su
> secreto `DATABASE_URL`, ALB HTTP, cluster ECS Fargate (api + web), secretos de aplicación,
> CloudWatch Logs, alarmas, dashboard, topic SNS y suscripciones de email. El presupuesto mensual
> es account-wide y se crea solo en prod.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../../../../docs/diagrams/architecture-staging-detail-dark.png">
  <img src="../../../../docs/diagrams/architecture-staging-detail.png" alt="Detalle de staging: AWS Cloud us-east-2 con VPC 10.20.0.0/16 en 2 AZ; subred pública con ALB HTTP y NAT Gateway; subred privada con ECS Fargate web/api y RDS PostgreSQL; Internet Gateway, VPC Endpoint S3, ECR, Secrets Manager, CloudWatch Logs, roles IAM de ECS y GitHub Actions publicando imágenes en ECR.">
</picture>

Más entornos y la comparación completa: [`docs/architecture.md`](../../../../docs/architecture.md).
Detalle de recursos, datos y flujos de staging:
[`docs/architecture-staging.md`](../../../../docs/architecture-staging.md).

## State remoto

| Dato | Valor |
|---|---|
| Bucket | `afperdomo-my-pets-tfstate` |
| Key | `staging/terraform.tfstate` |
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
| VPC | `10.20.0.0/16` (`my-pets-staging-vpc`) |
| Zonas | `us-east-2a`, `us-east-2b` |
| Subredes públicas | `10.20.0.0/24`, `10.20.1.0/24` |
| Subredes privadas | `10.20.10.0/24`, `10.20.11.0/24` |
| NAT Gateway | 1 en subred pública, con Elastic IP |
| S3 Gateway Endpoint | Adjunto a la route table privada |
| Security groups | `alb`, `ecs`, `rds` |

Reglas principales:

- `alb`: TCP 80 desde `0.0.0.0/0`; salida TCP 80/8080 hacia `ecs`.
- `ecs`: entrada TCP 80/8080 desde `alb`; salida TCP 443 a internet (vía NAT), TCP 5432 hacia
  `rds` y DNS TCP/UDP 53.
- `rds`: entrada TCP 5432 desde `ecs`; sin salida.

## Base de datos

| Recurso | Valor |
|---|---|
| Motor | PostgreSQL 16 |
| Identifier | `my-pets-staging-postgres` |
| Instancia | `db.t4g.micro` |
| Almacenamiento | 20 GB gp3 cifrado |
| Red | 2 subredes privadas + SG `rds` (solo ECS :5432) |
| Base de datos | `my_pets` |
| Backup retention | 1 día |
| `deletion_protection` | `false` |
| `skip_final_snapshot` | `true` |
| Secreto | `my-pets-staging-database-url` en Secrets Manager (`DATABASE_URL` con `sslmode=require`) |

La contraseña maestra se genera con `random_password` y no se escribe en `tfvars`; el secreto se
consume desde ECS. El valor queda en el state remoto cifrado; tratalo como sensible.

## Cómputo y ALB

| Recurso | Valor |
|---|---|
| ALB | HTTP :80 en subredes públicas; `/` → web, `/api/*` → api |
| Cluster ECS | `my-pets-staging` |
| Servicios ECS | `my-pets-staging-api` y `my-pets-staging-web` |
| Plataforma | Fargate en subredes privadas, sin IP pública |
| Imagen inicial | tag `a17c624` (API y web) |
| CPU/memoria | `256` / `512` MB por tarea |
| `desired_count` | `1` tarea por servicio |
| Task role / Execution role | `my-pets-staging-ecs-task` / `my-pets-staging-ecs-execution` |
| Log groups | `/ecs/my-pets-staging-api` y `/ecs/my-pets-staging-web` (7 días) |
| Secreto de app | `my-pets-staging-app-secrets` con `JWT_SECRET`, `GOOGLE_CLIENT_ID` y `GOOGLE_CLIENT_SECRET` |

`GOOGLE_CLIENT_ID` y `GOOGLE_CLIENT_SECRET` se crean vacíos; se pueden completar más adelante en
Secrets Manager. El `JWT_SECRET` se genera automáticamente. Las task definitions usan imágenes por
tag SHA inmutable, nunca `latest`.

Los servicios ECS se crean con Terraform; cada merge a `develop` publica nuevas imágenes en ECR y
actualiza automáticamente la task definition y el servicio ECS con el SHA del commit (ver
[`docs/deploy.md`](../../../../docs/deploy.md)).

## Observabilidad

| Recurso | Valor |
|---|---|
| Topic SNS | `my-pets-staging-alarms` |
| Suscripciones | Una por cada email de `alarm_emails` (requiere confirmar el correo) |
| Alarmas | CPU/memoria ECS, 5xx ALB, hosts no saludables y CPU/espacio libre RDS |
| Dashboard | `my-pets-staging` en CloudWatch → Dashboards |
| Presupuesto | No en staging; el presupuesto account-wide se crea desde prod |

## Variables

| Variable | Tipo | Default | Valor en staging | Descripción |
|---|---|---|---|---|
| `aws_region` | string | `us-east-2` | `us-east-2` | Región AWS; el SCP solo permite `us-east-2` |
| `aws_account_id` | string | — (obligatorio) | definido en `terraform.tfvars` | Cuenta AWS usada por `allowed_account_ids` |
| `project_name` | string | `my-pets` | `my-pets` | Prefijo de recursos y tags |
| `environment` | string | — | `staging` | Entorno; solo `staging` o `prod` |
| `owner` | string | `afperdomo2` | `afperdomo2` | Owner para tags |
| `repository` | string | `afperdomo2/my_pets_monorepo` | igual | Repositorio de origen para tags |
| `alarm_emails` | list(string) | `[]` | emails reales en `terraform.tfvars` | Emails suscriptos a SNS (y al presupuesto en prod) |

`terraform.tfvars` está **ignorado por git**. Se versiona solo `terraform.tfvars.example`:

```bash
cp terraform.tfvars.example terraform.tfvars
```

## Uso

```bash
cd infra/terraform/environments/staging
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
make tf-plan-staging
make tf-apply-staging
make tf-destroy-staging
make tf-validate
```

## Destruir staging

```bash
cd infra/terraform/environments/staging
terraform destroy
```

Es seguro para este entorno de práctica: no contiene datos productivos. Antes de destruir, verificá
que no haya un deploy en curso.

## Recursos previstos

| Subfase | Recursos |
|---|---|
| 2.2 | Usuario IAM `my-pets-ci` y permisos de CI (manual) |
| 2.3 | ECR `my-pets-staging-api` y `my-pets-staging-web` ✅ |
| 2.4 | VPC, subredes, NAT Gateway, S3 Gateway Endpoint, security groups ✅ |
| 2.5 | RDS PostgreSQL, Secrets Manager ✅ |
| 2.6 | ECS Fargate, ALB, CloudWatch Logs ✅ |
| 2.7 | SNS, alarmas CloudWatch y dashboard (sin presupuesto) ✅ |

El detalle de state, credenciales y convenciones está en
[`../../README.md`](../../README.md).
