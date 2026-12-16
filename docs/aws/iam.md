# Usuarios y permisos de AWS

Guía de los usuarios IAM que usan GitHub Actions y Terraform en este proyecto. Los usuarios se
crearon manualmente fuera del Terraform de aplicación (bootstrap) para no administrar la identidad
que ejecuta Terraform desde el mismo state.

## Usuarios

| Usuario | Uso | Secretos en GitHub | Workflows |
|---|---|---|---|
| `my-pets-ci` | Build/push a ECR y deploy de imágenes a ECS | `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, `AWS_REGION` | `deploy-staging.yml`, `deploy-prod.yml` |
| `my-pets-tf-ci` | `terraform plan` y `terraform apply` de staging y prod | `TF_AWS_ACCESS_KEY_ID`, `TF_AWS_SECRET_ACCESS_KEY`, `TF_AWS_REGION` | `terraform-plan.yml`, `terraform-staging.yml`, `terraform-prod.yml` |

Se mantienen separados por mínimo privilegio: un compromiso del usuario de deploy de la aplicación
no da permisos para modificar la red, RDS, IAM ni el state de Terraform; el usuario de Terraform
solo se usa cuando cambia infraestructura y tiene aprobación en prod.

## Policies de `my-pets-ci`

`my-pets-ci-policy` está acotada a:

- ECR: autenticación, push y pull en los 4 repositorios `my-pets-staging-*` y `my-pets-prod-*`.
- ECS: registrar y describir task definitions; describir y actualizar los servicios
  `my-pets-staging-api`, `my-pets-staging-web`, `my-pets-prod-api` y `my-pets-prod-web`.
- `iam:PassRole` solo sobre los 4 roles ECS (`-ecs-execution` y `-ecs-task`) con
  `iam:PassedToService = ecs-tasks.amazonaws.com`.
- Logs: lectura de log streams y eventos en `/ecs/my-pets-*`.
- `sts:GetCallerIdentity`.

Además tiene adjunta `my-pets-ci-read-policy` con permisos de solo lectura para
`elasticloadbalancing:DescribeLoadBalancers`, `elasticloadbalancing:DescribeTargetGroups` y
`cloudfront:ListDistributions`, necesarios para resolver el target group durante el deploy y para
el smoke test post-deploy en staging y prod.

## Policies de `my-pets-tf-ci`

Las políticas se separan porque una policy administrada de IAM tiene un límite de **6144
caracteres** y la principal ya quedó cerca del límite.

| Policy | Alcance |
|---|---|
| `my-pets-tf-ci-policy` | State S3 (`afperdomo-my-pets-tfstate`), red EC2, ECR, RDS, Secrets Manager, ECS, ELB, CloudWatch Logs, roles IAM `my-pets-*`, `iam:PassRole` a roles ECS, alarmas CloudWatch y `sts:GetCallerIdentity` |
| `my-pets-tf-ci-elb-policy` | `elasticloadbalancing:Modify*`, `ec2:ValidateSecurityGroupQuotasForInterface` y creación del service-linked role de ELB |
| `my-pets-tf-ci-observability-policy` | Dashboards y alarmas de CloudWatch, topics/suscripciones SNS `my-pets-*` y AWS Budgets |
| `my-pets-tf-ci-cloudfront-policy` | Distribuciones y response headers policies de CloudFront (recursos globales) y lectura de prefix lists administrados |

Todas las policies con servicios regionales están acotadas a `us-east-2`. Las acciones de Budgets
son globales y se permiten sobre `*` porque es un presupuesto account-wide.

## Reglas de operación

- Las access keys viven solo en GitHub Secrets y en la copia local fuera del repositorio (permisos
  `600`); nunca se commitean.
- Si se agrega un recurso nuevo a Terraform, hay que revisar si el usuario `my-pets-tf-ci` necesita
  nuevos permisos. Si la policy principal está cerca del límite de 6144 caracteres, crear una policy
  adicional y adjuntarla al usuario.
- Un error `AccessDenied` en un workflow de Terraform suele significar permiso faltante en
  `my-pets-tf-ci`; revisar el evento de CloudTrail o el mensaje del job antes de ampliar la policy.
- Ante una filtración de credenciales: desactivar la access key en IAM, crear una nueva, actualizar
  el secret correspondiente en GitHub y revisar CloudTrail.
- Rotar las claves manualmente de forma periódica.

## Escenario real: cómo se crean estos usuarios

En un proyecto productivo, el usuario/rol de CI **no se crea con el Terraform de la aplicación**:

1. Lo crea el equipo de plataforma, DevOps o seguridad en un **stack de bootstrap/seguridad
   separado**, ejecutado con credenciales administrativas.
2. Lo recomendado es usar **GitHub OIDC → IAM Role** para que los workflows obtengan credenciales
   temporales sin access keys de larga duración.
3. Los usuarios humanos se gestionan con **IAM Identity Center/SSO** o los administra la
   organización, no con usuarios IAM sueltos.
4. El Terraform de aplicación no debe administrar la identidad que lo autentica: sería un problema
   de huevo y gallina y un riesgo de quedarse sin permisos para aplicar cambios.

En este proyecto de práctica se mantienen los usuarios IAM manuales con access keys como
simplificación. Si se migra a OIDC, los workflows solo cambian la forma de autenticarse; la
separación entre `ci` y `tf-ci` y sus permisos se mantiene.
