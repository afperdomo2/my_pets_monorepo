# Módulo network

Crea una VPC por entorno con 2 subredes públicas, 2 privadas, IGW, un NAT Gateway, S3 Gateway
Endpoint y los security groups de ALB, ECS y RDS.

## Uso

```hcl
module "network" {
  source = "../../modules/network"

  name                 = "my-pets-staging"
  vpc_cidr             = "10.20.0.0/16"
  azs                  = ["us-east-2a", "us-east-2b"]
  public_subnet_cidrs  = ["10.20.0.0/24", "10.20.1.0/24"]
  private_subnet_cidrs = ["10.20.10.0/24", "10.20.11.0/24"]
}
```

## Variables

| Variable | Descripción |
|---|---|
| `name` | Prefijo de nombres |
| `vpc_cidr` | CIDR de la VPC |
| `azs` | Exactamente 2 AZs |
| `public_subnet_cidrs` | Exactamente 2 CIDRs públicos |
| `private_subnet_cidrs` | Exactamente 2 CIDRs privados |
| `alb_ingress_prefix_list_id` | Prefix list opcional para el ingreso HTTP al ALB (default `null` = `0.0.0.0/0`) |

## Outputs

`vpc_id`, `public_subnet_ids`, `private_subnet_ids`, `alb_security_group_id`,
`ecs_security_group_id`, `rds_security_group_id`, `nat_gateway_id`, `nat_gateway_public_ip`,
`s3_endpoint_id`, `availability_zones`.

## Security groups

| SG | Inbound | Outbound |
|---|---|---|
| `alb` | TCP 80 desde `0.0.0.0/0` (staging) o desde el prefix list de CloudFront (prod) | TCP 80/8080 hacia `ecs` |
| `ecs` | TCP 80/8080 desde `alb` | TCP 443 a `0.0.0.0/0`; TCP 5432 hacia `rds`; DNS TCP/UDP 53 |
| `rds` | TCP 5432 desde `ecs` | Sin salida |

Las reglas se definen con `aws_vpc_security_group_ingress_rule` y
`aws_vpc_security_group_egress_rule` para evitar dependencias circulares entre los grupos.

## Notas

- Un solo NAT Gateway por entorno, en la primera subred pública. Es un punto único de falla y un
  costo aproximado de USD 32/mes; suficiente para este proyecto de práctica.
- Las tareas ECS necesitan el NAT para ECR, Secrets Manager, CloudWatch y Google OAuth. El S3
  Gateway Endpoint es gratis y reduce el tráfico de capas de ECR.
- RDS queda en subredes privadas y no tiene salida a internet.
