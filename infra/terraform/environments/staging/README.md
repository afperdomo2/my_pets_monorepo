# Terraform — staging

Entorno de integración de My Pets. Se despliega desde `develop` y se puede destruir después de
probar para ahorrar crédito.

> **Alcance actual (2.3):** provider, backend remoto, tags y los repos ECR `my-pets-staging-api` y
> `my-pets-staging-web`. El diagrama muestra la arquitectura objetivo; red, RDS, ECS y ALB se agregan
> en las subfases 2.4–2.6.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../../../../docs/diagrams/architecture-staging-dark.png">
  <img src="../../../../docs/diagrams/architecture-staging.png" alt="Staging: usuario → ALB HTTP → ECS Fargate (web y api) → RDS PostgreSQL; GitHub Actions publica imágenes en ECR.">
</picture>

Más entornos y la comparación completa: [`docs/architecture.md`](../../../../docs/architecture.md).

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

## Variables

| Variable | Tipo | Default | Valor en staging | Descripción |
|---|---|---|---|---|
| `aws_region` | string | `us-east-2` | `us-east-2` | Región AWS; el SCP solo permite `us-east-2` |
| `aws_account_id` | string | — (obligatorio) | definido en `terraform.tfvars` | Cuenta AWS usada por `allowed_account_ids` |
| `project_name` | string | `my-pets` | `my-pets` | Prefijo de recursos y tags |
| `environment` | string | — | `staging` | Entorno; solo `staging` o `prod` |
| `owner` | string | `afperdomo2` | `afperdomo2` | Owner para tags |
| `repository` | string | `afperdomo2/my_pets_monorepo` | igual | Repositorio de origen para tags |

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
| 2.4 | VPC, subredes, NAT Gateway, security groups |
| 2.5 | RDS PostgreSQL, Secrets Manager |
| 2.6 | ECS Fargate, ALB, CloudWatch Logs |

El detalle de state, credenciales y convenciones está en
[`../../README.md`](../../README.md).
