# Terraform — My Pets

Infraestructura AWS del proyecto. Región **`us-east-2`** (el SCP de la organización bloquea otras
regiones).

## Estructura

```
infra/terraform/
├── bootstrap/state/             # Bucket S3 de state (se ejecuta una vez)
│   └── README.md
├── modules/                     # Módulos reutilizables (se agregan en 2.2–2.6)
└── environments/
    ├── staging/
    │   ├── README.md
    │   ├── backend.tf           # State remoto S3
    │   ├── providers.tf         # Provider AWS + default_tags
    │   ├── versions.tf          # Versiones de Terraform y provider
    │   ├── variables.tf
    │   ├── locals.tf
    │   ├── main.tf              # Recursos del entorno (vacío en 2.1)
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
`.example` usan placeholders: copialos a `terraform.tfvars` y reemplazá `aws_account_id` y
`state_bucket_name` por los valores reales de tu cuenta. El state del bootstrap es local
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
- **Sin secretos en `tfvars`**: las contraseñas se generan/guardan en Secrets Manager en 2.5.
- **`terraform fmt`, `validate` y `plan`** antes de aplicar.
- **Módulos sin provider**: el root module del entorno configura AWS.
- **Destruir staging** después de probar; prod con `deletion_protection` y backups en 2.5.
- **No commitear** `.terraform/`, `*.tfstate`, `*.tfplan`, `*.tfvars` (solo `.example`).

## Credenciales

Terraform usa las credenciales temporales de AWS CLI:

```bash
eval "$(aws configure export-credentials --format env)"
aws sts get-caller-identity
```

No se guardan access keys en el repositorio. El usuario de CI `my-pets-ci` se crea en 2.2 y se
configura como GitHub Secret, no como archivo local.
