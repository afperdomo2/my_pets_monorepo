# 🔐 Política de seguridad

## Versiones soportadas

| Rama | Entorno | ¿Recibe parches de seguridad? |
|---|---|---|
| `main` | Producción | ✅ Sí |
| `develop` | Staging | ✅ Sí (se promueve a `main` por el flujo normal) |

Las ramas de trabajo (`feature/*`, `fix/*`, `chore/*`, etc.) no reciben parches directos: el
arreglo se integra a `develop` y sigue el flujo de promoción.

## Cómo reportar una vulnerabilidad

**No abras un issue público** para vulnerabilidades, credenciales expuestas ni datos sensibles.

Usá **GitHub Security Advisories** (canal privado):

1. Entrá a la pestaña **Security** del repositorio
   [`afperdomo2/my_pets_monorepo`](https://github.com/afperdomo2/my_pets_monorepo/security).
2. Elegí **Report a vulnerability**.
3. Describí el impacto, los pasos para reproducirlo y, si es posible, una prueba de concepto.

Si el canal de advisories no está disponible, contactá al mantenedor por un canal privado antes de
publicar cualquier detalle.

### Qué incluir

- Componente afectado (API, frontend, Terraform, workflows).
- Versión, rama o commit donde se reproduce.
- Impacto estimado y escenario de explotación.
- Pasos de reproducción o PoC mínima.
- Si encontraste credenciales expuestas, **no las pegues**: indicá dónde están y rotalas vos mismo
  si tenés acceso.

### Qué esperar

| Etapa | Plazo objetivo |
|---|---|
| Acuse de recibo | 72 h hábiles |
| Evaluación inicial y severidad | 7 días |
| Corrección de severidad crítica/alta | 30 días |
| Corrección de severidad media/baja | 90 días |

Los plazos son objetivos de buena fe para un proyecto mantenido por una sola persona; pueden variar
según complejidad y disponibilidad. Coordinamos la divulgación pública después de publicar el
arreglo.

## Alcance

Quedan dentro del alcance:

- API Go (`apps/api/`) y frontend Vue (`apps/web/`).
- Infraestructura Terraform (`infra/terraform/`) y configuración de despliegue.
- Workflows de GitHub Actions, Dockerfiles y scripts del repositorio.

Quedan fuera del alcance:

- Pruebas de denegación de servicio o carga contra entornos compartidos.
- Ingeniería social y ataques físicos.
- Vulnerabilidades en dependencias de terceros sin impacto demostrable en este proyecto: reportalas
  aguas arriba y, si aplica, abrí un issue normal si no es sensible.

## Buenas prácticas para colaboradores

- Nunca commitees `.env`, `terraform.tfvars` reales, tokens ni claves.
- Los secretos se guardan en GitHub Secrets y AWS Secrets Manager, nunca en el código.
- Los logs no deben incluir contraseñas, tokens ni datos personales.
- Revisá [`RUNBOOK.md`](RUNBOOK.md) §6 para el procedimiento de rotación de secretos.
