# Módulo `cloudfront`

Crea una distribución de CloudFront para publicar la aplicación de prod por HTTPS usando el dominio
por defecto de CloudFront (sin dominio propio ni certificado ACM).

- Origen: ALB por HTTP en el puerto 80.
- Redirección HTTP → HTTPS en el borde.
- Sin caché: política administrada `Managed-CachingDisabled`.
- Reenvía cookies, headers, query strings y métodos al origen salvo el header `Host`
  (`Managed-AllViewerExceptHostHeader`).
- Response headers policy con HSTS, `X-Content-Type-Options`, `X-Frame-Options` y `Referrer-Policy`.
- `PriceClass_100` por defecto para reducir el costo.

## Uso

```hcl
module "cloudfront" {
  source = "../../modules/cloudfront"

  name         = "my-pets-prod"
  alb_dns_name = module.alb.alb_dns_name
}
```

## Variables

| Variable | Default | Descripción |
|---|---|---|
| `name` | — | Prefijo de nombres de los recursos |
| `alb_dns_name` | — | DNS público del ALB origen |
| `price_class` | `PriceClass_100` | Price class de CloudFront |

## Outputs

`distribution_id`, `distribution_arn`, `domain_name`, `hosted_zone_id`.

## Notas

- Pensado para prod; staging sigue usando el ALB HTTP directo.
- El security group del ALB de prod debe aceptar HTTP solo desde el prefix list de CloudFront.
- Las cookies de autenticación requieren detectar HTTPS detrás de CloudFront/ALB; el API lo resuelve
  con `CloudFront-Forwarded-Proto`, `X-Forwarded-Proto` y `APP_URL`.
