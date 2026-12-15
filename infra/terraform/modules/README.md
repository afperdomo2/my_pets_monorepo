# Módulos Terraform

`ecr`, `network`, `rds`, `alb`, `ecs` y `observability` están implementados (subfases 2.3–2.7).
El módulo `cloudfront` se incorpora en la Fase 5. Cada módulo debe ser reutilizable entre staging y
prod, recibir el entorno por variable y no declarar providers.

| Módulo | Responsabilidad | Subfase |
|---|---|---|
| `ecr` | Repos ECR, lifecycle, scan on push, tags inmutables | 2.3 ✅ |
| `network` | VPC, subredes, IGW, NAT Gateway, security groups | 2.4 ✅ |
| `rds` | PostgreSQL 16, subnet group privado, Secrets Manager | 2.5 ✅ |
| `ecs` | Cluster, task definitions, services y CloudWatch Logs | 2.6 ✅ |
| `alb` | ALB, target groups y listener rules | 2.6 ✅ |
| `observability` | Alarmas CloudWatch, dashboard, SNS y presupuesto | 2.7 ✅ |
| `cloudfront` | Distribución HTTPS sin dominio propio (prod) | 5 |

El usuario IAM de CI se creó manualmente en 2.2; no vive en un módulo Terraform.

## Convenciones

- Un módulo no declara `provider`; lo recibe del root module del entorno.
- Variables con `description`, `type` y `validation` cuando aplique.
- Outputs explícitos para todo lo que consuma otro módulo.
- Tags comunes inyectados desde el root module; no duplicar tags dentro del módulo.
- Sin secretos en variables, `tfvars` ni outputs. La contraseña de RDS se genera con
  `random_password` y vive en Secrets Manager; el state de Terraform se cifra en S3 y se trata como
  sensible porque contiene ese valor.
- Los recursos con datos (RDS) llevan `deletion_protection` y backups en prod.
- Los roles IAM de ECS se llaman `${name}-ecs-execution` y `${name}-ecs-task` para coincidir con
  los permisos de `my-pets-ci`.
