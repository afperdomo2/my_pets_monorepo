# Módulo ECR

Crea un repositorio ECR con tags inmutables, scan on push, cifrado AES256 y lifecycle policy.

## Uso

```hcl
module "ecr_api" {
  source = "../../modules/ecr"
  name   = "my-pets-staging-api"
}
```

## Variables

| Variable | Default | Descripción |
|---|---|---|
| `name` | — | Nombre del repositorio (obligatorio) |
| `image_tag_mutability` | `IMMUTABLE` | Evita sobrescribir tags; usar tags por SHA |
| `scan_on_push` | `true` | Escaneo básico al publicar |
| `max_image_count` | `10` | Imágenes retenidas por lifecycle |
| `untagged_retention_days` | `7` | Días antes de expirar imágenes sin tag |
| `force_delete` | `false` | Permitir destroy con imágenes (staging: `true`) |

## Outputs

- `repository_name`
- `repository_url`
- `repository_arn`

## Nota

Con `IMMUTABLE` no se puede reescribir `latest` en cada build. Los workflows deben publicar tags
inmutables por SHA (`my-pets-staging-api:<sha>`).
