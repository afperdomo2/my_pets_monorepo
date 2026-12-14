# Terraform — bootstrap del state

Root module **de una sola vez** para crear el bucket S3 que guarda el state de staging y prod.

No es un entorno de aplicación. Usa **state local** (`terraform.tfstate`, ignorado por git) porque el
bucket que crea todavía no existe.

## Qué crea

| Recurso | Configuración |
|---|---|
| `aws_s3_bucket` | `afperdomo-my-pets-tfstate` |
| Versioning | Habilitado |
| Cifrado | SSE-S3 (`AES256`) |
| Block Public Access | ACLea, políticas y buckets públicos bloqueados |
| Ownership | `BucketOwnerEnforced` |
| Lifecycle | Aborta multipart incompletos a 7 días; expira versiones no actuales a 90 días |
| Policy | Deniega `s3:*` sin TLS (`aws:SecureTransport = false`) |
| Protección | `prevent_destroy = true` |

## Variables

| Variable | Tipo | Default | Descripción |
|---|---|---|---|
| `aws_region` | string | `us-east-2` | Región del bucket; el SCP solo permite `us-east-2` |
| `aws_account_id` | string | — (obligatorio) | Cuenta AWS usada por `allowed_account_ids`; se toma de `terraform.tfvars` |
| `state_bucket_name` | string | — (obligatorio) | Nombre global del bucket de state; se toma de `terraform.tfvars` |
| `project_name` | string | `my-pets` | Proyecto para tags |
| `owner` | string | `afperdomo2` | Owner para tags |
| `repository` | string | `afperdomo2/my_pets_monorepo` | Repositorio para tags |

`terraform.tfvars` está **ignorado por git**. Se versiona solo `terraform.tfvars.example`:

```bash
cp terraform.tfvars.example terraform.tfvars
```

## Uso

```bash
cd infra/terraform/bootstrap/state
cp terraform.tfvars.example terraform.tfvars
eval "$(aws configure export-credentials --format env)"

terraform init
terraform fmt -recursive
terraform validate
terraform plan -out=tfplan
terraform show tfplan
terraform apply tfplan
```

Outputs:

```bash
terraform output state_bucket_name
terraform output state_bucket_arn
```

Desde la raíz:

```bash
make tf-bootstrap-plan
make tf-bootstrap-apply
```

## Después del bootstrap

Configurá los `backend.tf` de staging y prod con:

| Entorno | Bucket | Key |
|---|---|---|
| staging | `afperdomo-my-pets-tfstate` | `staging/terraform.tfstate` |
| prod | `afperdomo-my-pets-tfstate` | `prod/terraform.tfstate` |

Luego:

```bash
cd ../../environments/staging
terraform init -reconfigure
```

El `prevent_destroy` evita borrar el bucket por accidente. Si alguna vez hay que destruirlo, se
requiere una decisión explícita y quitar esa protección.

## Referencias

- [`../../README.md`](../../README.md) — Terraform del proyecto.
- [`../../../../docs/architecture.md`](../../../../docs/architecture.md) — arquitectura por entorno.
