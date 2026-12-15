# Módulo `observability`

Crea la observabilidad de un entorno en AWS:

- Topic SNS `my-pets-<env>-alarms` con suscripciones de email.
- Alarmas de CloudWatch para ECS (CPU y memoria de API y web), ALB (5xx del ELB, 5xx de
  targets y hosts no saludables) y RDS (CPU y espacio libre).
- Dashboard de CloudWatch `my-pets-<env>` con widgets de ALB, ECS y RDS.
- Presupuesto mensual account-wide de AWS Budgets, opcional con `create_budget = true` (se crea
  una sola vez desde prod para no duplicarlo en la cuenta).

## Ejemplo

```hcl
module "observability" {
  source = "../../modules/observability"

  name                            = "my-pets-staging"
  aws_region                      = var.aws_region
  alarm_emails                    = var.alarm_emails
  ecs_cluster_name                = module.ecs.cluster_name
  ecs_api_service_name            = module.ecs.api_service_name
  ecs_web_service_name            = module.ecs.web_service_name
  alb_arn_suffix                  = module.alb.alb_arn_suffix
  alb_api_target_group_arn_suffix = module.alb.api_target_group_arn_suffix
  alb_web_target_group_arn_suffix = module.alb.web_target_group_arn_suffix
  db_identifier                   = module.rds.db_identifier
}
```

En prod se agrega:

```hcl
  create_budget    = true
  budget_name      = "my-pets-monthly-budget"
  budget_limit_usd = var.monthly_budget_usd
```

## Variables

| Variable | Default | Descripción |
|---|---|---|
| `name` | — | Prefijo de recursos |
| `aws_region` | — | Región para el dashboard |
| `alarm_emails` | `[]` | Lista de emails para SNS y Budgets |
| `ecs_cluster_name` | — | Cluster ECS |
| `ecs_api_service_name` | — | Servicio ECS de API |
| `ecs_web_service_name` | — | Servicio ECS de web |
| `alb_arn_suffix` | — | ARN suffix del ALB |
| `alb_api_target_group_arn_suffix` | — | ARN suffix del target group de API |
| `alb_web_target_group_arn_suffix` | — | ARN suffix del target group de web |
| `db_identifier` | — | Identifier de RDS |
| `ecs_cpu_threshold` | `80` | Umbral de CPU de ECS (%) |
| `ecs_memory_threshold` | `80` | Umbral de memoria de ECS (%) |
| `alb_5xx_threshold` | `5` | Umbral de 5xx en 5 minutos |
| `rds_cpu_threshold` | `80` | Umbral de CPU de RDS (%) |
| `rds_free_storage_threshold_bytes` | `2147483648` | Espacio libre mínimo de RDS (2 GiB) |
| `create_budget` | `false` | Crear el presupuesto mensual |
| `budget_name` | `<name>-monthly-budget` | Nombre del presupuesto |
| `budget_limit_usd` | `25` | Límite mensual en USD |

## Outputs

`alarm_topic_arn`, `alarm_topic_name`, `dashboard_name`, `budget_name`, `alarm_names`.

## Notas

- Las suscripciones de email de SNS requieren confirmar el correo la primera vez.
- El presupuesto es account-wide; se crea solo en prod con `create_budget = true`.
- No se agregan widgets de Logs Insights para evitar costos por consultas; los logs siguen
  disponibles en los log groups de ECS.
- Terraform necesita permisos de CloudWatch dashboards, SNS y Budgets en el usuario `my-pets-tf-ci`
  (ver `docs/aws/iam.md`).
