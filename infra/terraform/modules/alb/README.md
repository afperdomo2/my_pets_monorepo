# Módulo alb

Crea un Application Load Balancer público en las subredes públicas con:

- Listener HTTP en el puerto 80.
- Regla por defecto: `/` y cualquier ruta no coincidente → target group `web` (puerto 8080,
  contenedor nginx sin root).
- Regla de prioridad 10: `/api/*` → target group `api` (puerto 8080).
- Health checks: `web` en `/`, `api` en `/health` (ambos esperan HTTP 200).

## Uso

```hcl
module "alb" {
  source = "../../modules/alb"

  name                  = "my-pets-staging"
  vpc_id                = module.network.vpc_id
  public_subnet_ids     = module.network.public_subnet_ids
  alb_security_group_id = module.network.alb_security_group_id
  deletion_protection   = false
}
```

## Variables

| Variable | Descripción |
|---|---|
| `name` | Prefijo de nombres del ALB y target groups |
| `vpc_id` | VPC de los target groups |
| `public_subnet_ids` | Exactamente 2 subredes públicas |
| `alb_security_group_id` | SG del ALB creado por `network` |
| `deletion_protection` | Protección contra borrado (default `false`) |
| `drop_invalid_header_fields` | Eliminar headers HTTP inválidos (default `false`) |

## Outputs

`alb_arn`, `alb_dns_name`, `alb_zone_id`, `listener_arn`, `web_target_group_arn`,
`api_target_group_arn`.

## Notas

- En staging no hay HTTPS: el listener es HTTP :80. En prod, CloudFront termina HTTPS y
  reenvía por HTTP al ALB; el security group del ALB se restringe al prefix list de CloudFront.
- En prod se habilita `drop_invalid_header_fields = true`.
- Los target groups usan `target_type = "ip"` porque Fargate con `awsvpc` registra IPs privadas.
- El target group web se llama `${var.name}-web-8080` y usa `create_before_destroy = true` para
  permitir futuras migraciones sin quedar bloqueado por el listener.
