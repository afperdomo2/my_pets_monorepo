# Terraform — My Pets

Infraestructura AWS del proyecto. Región **`us-east-2`** (el SCP de la organización bloquea otras
regiones).

## Estructura

```
infra/terraform/
├── bootstrap/state/             # Bucket S3 de state (se ejecuta una vez)
│   └── README.md
├── modules/                     # Módulos reutilizables: ecr, network, rds, alb, ecs, observability, cloudfront
└── environments/
    ├── staging/
    │   ├── README.md
    │   ├── backend.tf           # State remoto S3
    │   ├── providers.tf         # Provider AWS + default_tags
    │   ├── versions.tf          # Versiones de Terraform y provider
    │   ├── variables.tf
    │   ├── locals.tf
    │   ├── main.tf              # Recursos del entorno (red + RDS + ECR + ALB + ECS + observabilidad)
    │   ├── outputs.tf
    │   ├── terraform.tfvars.example
    │   └── .terraform.lock.hcl
    └── prod/
        ├── README.md
        └── ...                  # Mismo esqueleto, state y valores propios
```

Cada entorno es un **root module independiente**. No se usan workspaces: el state se separa por
directorio y por key de S3.

Los `terraform.tfvars` reales están ignorados por git; se versionan solo los `.example`. Los
`.example` usan placeholders: copialos a `terraform.tfvars` y reemplazá `aws_account_id`,
`state_bucket_name` y `alarm_emails` por los valores reales de tu cuenta. El state del bootstrap es local
(`bootstrap/state/terraform.tfstate`, ignorado) porque todavía no existe el bucket que va a crear.

## State remoto

| Entorno | Bucket | Key |
|---|---|---|
| staging | `afperdomo-my-pets-tfstate` | `staging/terraform.tfstate` |
| prod | `afperdomo-my-pets-tfstate` | `prod/terraform.tfstate` |

Configuración:

- Bucket S3 **dedicado al proyecto**, con versioning, SSE, Block Public Access y policy que rechaza
  HTTP sin TLS.
- `encrypt = true`.
- `use_lockfile = true` (Terraform ≥ 1.10; no requiere DynamoDB).
- Un state por entorno, nunca compartido.
- El state se trata como dato sensible: puede contener valores derivados de secretos.
- `*.tfstate`, `*.tfvars` y `.terraform/` están ignorados por git; se versionan los `.example` y
  `.terraform.lock.hcl`.
- El bucket se crea con un **bootstrap** separado, no con el state que va a contener.

## Bootstrap del state

Solo la primera vez. Crea `afperdomo-my-pets-tfstate` con state local:

```bash
cd infra/terraform/bootstrap/state
cp terraform.tfvars.example terraform.tfvars
eval "$(aws configure export-credentials --format env)"

terraform init
terraform plan -out=tfplan
terraform show tfplan
terraform apply tfplan
```

No commitees `terraform.tfvars` ni `terraform.tfstate`; ya están ignorados. El bucket tiene
`prevent_destroy`, así que un `destroy` accidental falla.

## Red por entorno

| Entorno | VPC | Subredes públicas | Subredes privadas | AZs |
|---|---|---|---|---|
| staging | `10.20.0.0/16` | `10.20.0.0/24`, `10.20.1.0/24` | `10.20.10.0/24`, `10.20.11.0/24` | `us-east-2a`, `us-east-2b` |
| prod | `10.30.0.0/16` | `10.30.0.0/24`, `10.30.1.0/24` | `10.30.10.0/24`, `10.30.11.0/24` | `us-east-2a`, `us-east-2b` |

Cada entorno tiene un NAT Gateway con Elastic IP en la primera subred pública, un S3 Gateway
Endpoint adjunto a la route table privada y los security groups `alb`, `ecs` y `rds`. En prod el
ingreso HTTP al ALB se restringe al prefix list `com.amazonaws.global.cloudfront.origin-facing`;
staging mantiene el ALB HTTP abierto. El módulo detallado está en
[`modules/network/README.md`](modules/network/README.md).

## Base de datos

| Entorno | Instancia | Almacenamiento | Backups | Protección | Secreto |
|---|---|---|---|---|---|
| staging | `db.t4g.micro` | 20 GB gp3 | 1 día | `deletion_protection = false`, sin snapshot final | `my-pets-staging-database-url` (recovery 0) |
| prod | `db.t4g.micro` | 20 GB gp3 | 1 día | `deletion_protection = true`, snapshot final | `my-pets-prod-database-url` (recovery 7) |

> La cuenta está en el plan **Free** de AWS: RDS solo permite `db.t4g.micro` single-AZ y backups
> de 1 día. Al pasar a plan Paid, cambiar prod a `db.t4g.small` y `backup_retention_period = 7`.

Cada instancia es PostgreSQL 16 privada en las 2 subredes privadas, con el SG `rds` que solo acepta
TCP 5432 desde `ecs`. La contraseña se genera con `random_password` y se guarda junto con el DSN
completo (`DATABASE_URL`) en Secrets Manager. El detalle está en
[`modules/rds/README.md`](modules/rds/README.md).

## Cómputo y ALB

| Entorno | Cluster ECS | Servicios | CPU/memoria | Tareas | Logs | Imagen inicial |
|---|---|---|---|---|---|---|
| staging | `my-pets-staging` | `my-pets-staging-api`, `my-pets-staging-web` | `256` / `512` | 1 por servicio | 7 días | `a17c624` |
| prod | `my-pets-prod` | `my-pets-prod-api`, `my-pets-prod-web` | `512` / `1024` | 2 por servicio | 30 días | `a17c624` |

- ALB HTTP :80 en subredes públicas: `/` → target group web (puerto 8080, `my-pets-<env>-web-8080`)
  y `/api/*` → target group api (puerto 8080). Health checks `/` y `/health`.
- Servicios Fargate en subredes privadas, `assign_public_ip = false`, conectados al SG `ecs`.
- Roles `${name}-ecs-execution` (ECR, CloudWatch Logs y Secrets Manager) y `${name}-ecs-task`
  (sin permisos AWS por ahora). Coinciden con los permisos de `my-pets-ci`.
- Secreto `${name}-app-secrets` con `JWT_SECRET` generado, y `GOOGLE_CLIENT_ID` /
  `GOOGLE_CLIENT_SECRET` vacíos para completar después.
- En staging `APP_URL` y `FRONTEND_URL` apuntan al DNS del ALB HTTP.
- En prod CloudFront publica HTTPS con su dominio por defecto y origen HTTP al ALB; el ALB solo
  acepta tráfico desde el prefix list de CloudFront y tiene `drop_invalid_header_fields = true`.
  `APP_URL` y `FRONTEND_URL` apuntan a `https://<dominio-cloudfront>` (módulo
  [`cloudfront`](modules/cloudfront/README.md)).
- Detalle en [`modules/alb/README.md`](modules/alb/README.md) y
  [`modules/ecs/README.md`](modules/ecs/README.md).

## Observabilidad y presupuesto

El módulo [`observability`](modules/observability/README.md) agrega por entorno:

- Topic SNS `${name}-alarms` con suscripciones de email desde `alarm_emails` (array en `tfvars`).
- Alarmas de CloudWatch para ECS (CPU y memoria), ALB (5xx del ELB, 5xx de targets y hosts no
  saludables) y RDS (CPU y espacio libre).
- Dashboard de CloudWatch `${name}` con widgets de ALB, ECS y RDS.
- Presupuesto mensual account-wide `my-pets-monthly-budget` de **$25 USD** (variable
  `monthly_budget_usd` en prod), con notificaciones al 50%, 80% y 100% real y 100% proyectado.
  Se crea solo desde prod (`create_budget = true`); staging no lo duplica.

## Comandos por entorno

```bash
cd infra/terraform/environments/staging
cp terraform.tfvars.example terraform.tfvars
eval "$(aws configure export-credentials --format env)"

terraform init
terraform fmt -recursive
terraform validate
terraform plan -out=tfplan
terraform show tfplan
# Revisar el plan antes de aplicar:
terraform apply tfplan
```

Para prod, repetir en `environments/prod` con su propio `terraform.tfvars` y state. Cada entorno
tiene su README con variables, diagrama y comandos:
[`environments/staging/README.md`](environments/staging/README.md) y
[`environments/prod/README.md`](environments/prod/README.md).

### Formateo y validación desde la raíz

```bash
make tf-fmt
make tf-validate
make tf-bootstrap-plan
make tf-bootstrap-apply
make tf-plan-staging
make tf-apply-staging
make tf-destroy-staging
make tf-plan-prod
make tf-apply-prod
make tf-destroy-prod
```

`tf-bootstrap-plan` y `tf-plan-*` requieren credenciales AWS. Los planes se guardan como `tfplan` en
el directorio de cada root module; `tf-apply-*` aplica exactamente ese plan. `tf-destroy-*` pide
confirmación; `tf-destroy-prod` además exige escribir `prod`.

## Buenas prácticas aplicadas

- **State remoto dedicado** en S3, con versioning, cifrado, Block Public Access, TLS obligatorio y
  lockfile.
- **Bootstrap separado** para el bucket de state; el bucket no se gestiona con el state que contiene.
- **Un state por entorno**; staging y prod no comparten estado.
- **Provider pinneado** y `.terraform.lock.hcl` versionado.
- **`allowed_account_ids`** para evitar aplicar en la cuenta equivocada.
- **`default_tags`** en el provider para que todos los recursos hereden proyecto, entorno y owner.
- **Sin secretos en `tfvars`**: la contraseña de RDS y el `JWT_SECRET` se generan con
  `random_password` y se guardan en Secrets Manager; el state se cifra en S3 y se trata como
  sensible.
- **Imágenes inmutables**: las task definitions usan tag SHA de ECR, nunca `latest`.
- **Cómputo privado**: Fargate en subredes privadas sin IP pública; el ALB es el único ingress.
- **`terraform fmt`, `validate` y `plan`** antes de aplicar.
- **Módulos sin provider**: el root module del entorno configura AWS.
- **Red en 2 AZ**: subredes públicas para ALB/NAT, subredes privadas para ECS/RDS y S3 Gateway
  Endpoint para evitar que el tráfico a S3 salga por NAT.
- **Security groups sin reglas inline**: reglas como recursos independientes para evitar ciclos
  entre ALB, ECS y RDS.
- **Destruir staging** después de probar; prod con `deletion_protection`, snapshot final y backups
  en RDS.
- **No commitear** `.terraform/`, `*.tfstate`, `*.tfplan`, `*.tfvars` (solo `.example`).

## Credenciales

Terraform usa las credenciales temporales de AWS CLI:

```bash
eval "$(aws configure export-credentials --format env)"
aws sts get-caller-identity
```

No se guardan access keys en el repositorio. Los usuarios `my-pets-ci` (ECR/ECS) y
`my-pets-tf-ci` (Terraform) se crean en el bootstrap y se configuran como GitHub Secrets. El
detalle de permisos y policies está en [`../../docs/aws/iam.md`](../../docs/aws/iam.md).
