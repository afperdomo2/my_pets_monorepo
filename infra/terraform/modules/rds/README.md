# Módulo rds

Crea una instancia RDS PostgreSQL privada en las subredes privadas del módulo `network`, con
contraseña generada por Terraform y un secreto de Secrets Manager que contiene el `DATABASE_URL`
completo listo para consumir por ECS.

## Uso

```hcl
module "rds" {
  source = "../../modules/rds"

  name                        = "my-pets-staging"
  private_subnet_ids          = module.network.private_subnet_ids
  rds_security_group_id       = module.network.rds_security_group_id
  instance_class              = "db.t4g.micro"
  allocated_storage           = 20
  multi_az                    = false
  backup_retention_period     = 1
  deletion_protection         = false
  skip_final_snapshot         = true
  apply_immediately           = true
  secret_recovery_window_days = 0
}
```

## Variables

| Variable | Default | Descripción |
|---|---|---|
| `name` | — | Prefijo de nombres |
| `private_subnet_ids` | — | Exactamente 2 subredes privadas |
| `rds_security_group_id` | — | SG de RDS creado por `network` |
| `db_name` | `my_pets` | Base de datos inicial |
| `master_username` | `my_pets_admin` | Usuario maestro |
| `engine_version` | `16` | Versión mayor de PostgreSQL |
| `instance_class` | `db.t4g.micro` | Clase de instancia |
| `allocated_storage` | `20` | GB iniciales |
| `storage_type` | `gp3` | Tipo de almacenamiento |
| `multi_az` | `false` | Multi-AZ |
| `backup_retention_period` | `1` | Días de backup |
| `deletion_protection` | `false` | Protección contra borrado |
| `skip_final_snapshot` | `true` | Snapshot final al destruir |
| `apply_immediately` | `false` | Aplicar cambios al instante |
| `secret_recovery_window_days` | `0` | Recuperación del secreto (0 o 7–30) |
| `sslmode` | `require` | Modo SSL del `DATABASE_URL` |

## Outputs

`db_instance_id`, `db_identifier`, `db_address`, `db_endpoint`, `db_port`, `db_name`,
`db_username`, `db_secret_arn`, `db_secret_name`, `db_subnet_group_name`.

## Notas

- La instancia es privada (`publicly_accessible = false`) y solo acepta tráfico desde el security
  group `ecs` por TCP 5432.
- La contraseña se genera con `random_password` y se guarda junto con el DSN en Secrets Manager como
  `DATABASE_URL`. El secreto se consume en ECS vía `secretsmanager:GetSecretValue` en 2.6.
- La contraseña y el secreto quedan en el state de Terraform (cifrado en S3); no se exponen en
  `tfvars` ni en outputs. Para evitarlo por completo habría que usar el secreto administrado por
  RDS y adaptar la API a variables separadas.
- Staging usa `skip_final_snapshot = true` y recovery window `0` para poder destruirlo; prod usa
  `deletion_protection = true`, snapshot final y recovery window `7`.
