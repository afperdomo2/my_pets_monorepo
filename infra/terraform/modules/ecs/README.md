# Módulo ecs

Crea el cluster ECS, los roles IAM, los log groups de CloudWatch, el secreto de secretos de la app,
las task definitions y los servicios Fargate de API y web.

## Recursos

- `aws_ecs_cluster` con nombre `var.name` (`my-pets-staging`, `my-pets-prod`).
- `aws_iam_role` `${var.name}-ecs-execution` con la política administrada
  `AmazonECSTaskExecutionRolePolicy` y acceso de solo lectura a `secretsmanager:GetSecretValue` sobre
  el secreto de RDS y el secreto de la app.
- `aws_iam_role` `${var.name}-ecs-task` sin permisos adicionales.
- Log groups `/ecs/${var.name}-api` y `/ecs/${var.name}-web`.
- Secreto `${var.name}-app-secrets` con `JWT_SECRET`, `GOOGLE_CLIENT_ID` y `GOOGLE_CLIENT_SECRET`.
- Task definitions Fargate de API (puerto 8080, `readonlyRootFilesystem`) y web (puerto 8080, nginx sin root).
- Servicios ECS Fargate en las subredes privadas, conectados a sus target groups del ALB.

## Uso

```hcl
module "ecs" {
  source = "../../modules/ecs"

  name                        = "my-pets-staging"
  private_subnet_ids          = module.network.private_subnet_ids
  ecs_security_group_id       = module.network.ecs_security_group_id
  api_repository_url          = module.ecr_api.repository_url
  web_repository_url          = module.ecr_web.repository_url
  image_tag                   = "a17c624"
  db_secret_arn               = module.rds.db_secret_arn
  app_url                     = "http://${module.alb.dns_name}"
  frontend_url                = "http://${module.alb.dns_name}"
  api_target_group_arn        = module.alb.api_target_group_arn
  web_target_group_arn        = module.alb.web_target_group_arn
  desired_count               = 1
  cpu                         = 256
  memory                      = 512
  log_retention_days          = 7
  secret_recovery_window_days = 0
}
```

## Variables

| Variable | Default | Descripción |
|---|---|---|
| `name` | — | Prefijo de cluster, servicios y roles |
| `private_subnet_ids` | — | Exactamente 2 subredes privadas |
| `ecs_security_group_id` | — | SG de las tareas ECS |
| `api_repository_url` | — | URL ECR de la API sin tag |
| `web_repository_url` | — | URL ECR de web sin tag |
| `image_tag` | — | Tag SHA inmutable (no `latest`) |
| `db_secret_arn` | — | ARN del secreto con `DATABASE_URL` |
| `app_url` | — | URL pública de la API |
| `frontend_url` | — | URL pública del frontend |
| `api_target_group_arn` | — | Target group del ALB para la API |
| `web_target_group_arn` | — | Target group del ALB para web |
| `desired_count` | `1` | Tareas por servicio |
| `cpu` | `256` | CPU Fargate por tarea |
| `memory` | `512` | Memoria Fargate en MB |
| `log_retention_days` | `7` | Retención de CloudWatch Logs |
| `secret_recovery_window_days` | `0` | Recovery del secreto de app |
| `google_client_id` | `""` | Google OAuth Client ID |
| `google_client_secret` | `""` | Google OAuth Client Secret (sensible) |

## Outputs

`cluster_name`, `cluster_arn`, `api_service_name`, `web_service_name`,
`api_task_definition_arn`, `web_task_definition_arn`, `api_log_group_name`, `web_log_group_name`,
`app_secret_arn`, `app_secret_name`, `execution_role_arn`, `task_role_arn`.

## Notas

- `container_definitions` de las task definitions y `task_definition` de los servicios tienen
  `ignore_changes` para que el CI pueda registrar nuevas revisiones con el nuevo SHA y actualizar
  el servicio sin que Terraform las revierta. `image_tag` es el valor de bootstrap para la
  creación inicial.
- `GOOGLE_CLIENT_ID` y `GOOGLE_CLIENT_SECRET` se crean vacíos; el `secret_string` tiene
  `ignore_changes` para poder completarlos después en Secrets Manager sin que Terraform los pise.
- Los nombres de cluster (`var.name`), servicios (`${var.name}-api`, `${var.name}-web`) y roles
  (`${var.name}-ecs-execution`, `${var.name}-ecs-task`) coinciden con los permisos del usuario CI
  `my-pets-ci`.
- Las tareas corren en subredes privadas con `assign_public_ip = false` y salen a internet por el
  NAT Gateway.
