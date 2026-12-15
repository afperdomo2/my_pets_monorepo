# Estilo de los diagramas

El repositorio usa dos generadores:

- **Arquitectura** — [stack-diagram](https://github.com/caru-ini/stack-diagram), con el tema
  engineered-paper: fondo de papel cuadriculado, logos oficiales en tiles, grupos etiquetados y
  flechas ortogonales con labels mono.
- **Flujos de ramas, CI/CD y despliegue** — [Diagram Design](https://github.com/cathrynlavery/diagram-design),
  con el perfil de proyecto **`my-pets`**.

## Arquitectura (stack-diagram)

| Entorno | Fuente editable | PNG claro | PNG oscuro |
|---|---|---|---|
| Local | [`architecture-local.html`](architecture-local.html) | [`architecture-local.png`](architecture-local.png) | [`architecture-local-dark.png`](architecture-local-dark.png) |
| Staging resumen | [`architecture-staging.html`](architecture-staging.html) | [`architecture-staging.png`](architecture-staging.png) | [`architecture-staging-dark.png`](architecture-staging-dark.png) |
| Staging detalle | [`architecture-staging-detail.html`](architecture-staging-detail.html) | [`architecture-staging-detail.png`](architecture-staging-detail.png) | [`architecture-staging-detail-dark.png`](architecture-staging-detail-dark.png) |
| Prod resumen | [`architecture.html`](architecture.html) | [`architecture.png`](architecture.png) | [`architecture-dark.png`](architecture-dark.png) |
| Prod detalle | [`architecture-prod-detail.html`](architecture-prod-detail.html) | [`architecture-prod-detail.png`](architecture-prod-detail.png) | [`architecture-prod-detail-dark.png`](architecture-prod-detail-dark.png) |

Cada HTML es autocontenido: fuentes, iconos y estilos van embebidos como data URIs. El tema oscuro
se renderiza con `data-theme="dark"` sobre el mismo HTML; no hay una fuente oscura separada.

Los PNG se generan con Chromium/Playwright a 2x capturando **solo el diagrama** (el `.canvas` de
stack-diagram o el `<svg>` de Diagram Design), nunca una captura del viewport completo de la página.
El encabezado y el lede siguen presentes en el HTML, pero no se incluyen en el PNG; así los cambios
de texto fuera del diagrama no recortan la parte inferior. Para el tema oscuro se usa
`data-theme="dark"` en stack-diagram o el archivo `-dark.html` en Diagram Design. Tamaños:

- Local: **2000×1080** (`1000×540`).
- Staging, prod y flujos CI/CD: **2560×1440** (`1280×720`).
- Staging detalle: **3200×2100** (`1600×1050`).
- Prod detalle: **3360×2100** (`1680×1050`).
- Pipeline de despliegue: **3200×1800** (`1600×900`).
- Configuración GitHub: **2560×1440** (`1280×720`).

Los logos de AWS salen de **AWS Architecture Icons**; los de Vue, Go, PostgreSQL, Google, Swagger y
Docker, de **svgl**; GitHub Actions, de **gilbarbara/logos**; el usuario, del set genérico de
stack-diagram.

### Reglas de los diagramas AWS

- AWS Cloud contiene la VPC y ECR; CloudFront queda como servicio global de borde.
- VPC con 2 AZ: subred pública (ALB + NAT Gateway) y subred privada (Fargate + RDS), más Internet
  Gateway en el borde de la VPC y S3 Gateway Endpoint (VPC Endpoint) dentro de la VPC.
- El nodo del balanceador se llama `Application Load Balancer` con rol `ALB · HTTP`; en prod
  CloudFront termina HTTPS y el origen al ALB es HTTP (`origin HTTP`).
- ECS Fargate, RDS, ECR, NAT Gateway, Internet Gateway y VPC Endpoint usan `tile bare` con el icono
  oficial de AWS.
- Flecha ECS → NAT Gateway etiquetada `443` para la salida HTTPS (ECR, Secrets Manager, CloudWatch,
  Google OAuth); RDS solo recibe tráfico desde ECS por `5432`.
- Las aristas internas de AWS usan `class="aws"` y el arrowhead abierto; las de deploy, `aws dash`.
- No se usa leyenda para las aristas AWS.
- Los diagramas detallados de staging y prod agregan Secrets Manager, CloudWatch (logs · alarmas ·
  dashboard), roles IAM de ECS, tag SHA de ECR, la flecha `web S3` hacia el VPC Endpoint y un bloque
  punteado `Observabilidad y costos` dentro de AWS Cloud, separado del flujo de request, con
  CloudWatch → SNS → Email (prod suma AWS Budgets → Email). No hay nodo SQS: las alarmas notifican
  por SNS y el presupuesto por AWS Budgets.
- El detalle de prod suma CloudFront (`HTTPS edge`) fuera de la VPC, `origin HTTP` hacia el ALB,
  tareas `x2` y logs de 30 días; su lede menciona observabilidad y presupuesto.
- Las reglas exactas de SGs quedan en `docs/architecture-staging.md` para no saturar el dibujo.

## Flujos de ramas y CI/CD (Diagram Design)

El perfil `my-pets` vive en `~/.diagram-design/profiles/my-pets.md`; el repositorio incluye el
marcador `.diagram-design` con `profile: my-pets`. Esta tabla permite recrear el perfil.

### Tokens

| Rol | Light | Dark | Uso |
|---|---|---|---|
| `paper` | `#f8f9fb` | `#171c26` | Fondo y relleno de nodos |
| `paper-2` | `#eef1f6` | `#202634` | Contenedores y fondos secundarios |
| `ink` | `#1f2430` | `#f3f5f9` | Texto y trazos principales |
| `muted` | `#5b6577` | `#aab3c2` | Texto secundario, rieles y flechas |
| `soft` | `#697283` | `#8f99aa` | Sublabels |
| `rule` | `rgba(31,36,48,0.12)` | `rgba(243,245,249,0.12)` | Líneas finas |
| `rule-solid` | `#c5cbd6` | `rgba(197,203,214,0.30)` | Bordes fuertes |
| `accent` | `#2f63c7` | `#6f9dff` | Foco: 1–2 elementos por diagrama |
| `accent-tint` | `rgba(47,99,199,0.08)` | `rgba(111,157,255,0.12)` | Relleno con borde de acento |
| `link` | `#2e5aa8` | `#78a7ff` | Enlaces y llamadas HTTP |

### Tipografía

| Rol | Familia | Uso |
|---|---|---|
| Título de página | Instrument Serif | H1 |
| Nombres | Geist | Nodos, leyendas, texto corrido |
| Técnico | Geist Mono | Ramas, tags, comandos, URLs |

### Archivos

| Archivo | Uso |
|---|---|
| [`gitflow.html`](gitflow.html) | Fuente editable del flujo de ramas, tema claro |
| [`gitflow-dark.html`](gitflow-dark.html) | Fuente editable del flujo de ramas, tema oscuro |
| [`gitflow.png`](gitflow.png) | Export 2x para README/CONTRIBUTING |
| [`gitflow-dark.png`](gitflow-dark.png) | Export 2x para modo oscuro |
| [`github-actions-staging.html`](github-actions-staging.html) | Fuente editable del flujo CI/CD de staging, tema claro |
| [`github-actions-staging-dark.html`](github-actions-staging-dark.html) | Fuente editable del flujo CI/CD de staging, tema oscuro |
| [`github-actions-staging.png`](github-actions-staging.png) | Export 2x del flujo CI/CD de staging |
| [`github-actions-staging-dark.png`](github-actions-staging-dark.png) | Export 2x en modo oscuro |
| [`deploy-pipeline.html`](deploy-pipeline.html) | Pipeline completo de despliegue, tema claro |
| [`deploy-pipeline-dark.html`](deploy-pipeline-dark.html) | Pipeline completo de despliegue, tema oscuro |
| [`deploy-pipeline.png`](deploy-pipeline.png) / [`deploy-pipeline-dark.png`](deploy-pipeline-dark.png) | Export 2x del pipeline |
| [`deploy-github-config.html`](deploy-github-config.html) | Secrets, variables y environments, tema claro |
| [`deploy-github-config-dark.html`](deploy-github-config-dark.html) | Secrets, variables y environments, tema oscuro |
| [`deploy-github-config.png`](deploy-github-config.png) / [`deploy-github-config-dark.png`](deploy-github-config-dark.png) | Export 2x de la configuración |

### Flujos de staging

| Flujo | Tipo Diagram Design | Fuentes claras / oscuras | PNG claro / oscuro |
|---|---|---|---|
| Usuario → frontend web | Secuencia | [`staging-flow-web.html`](staging-flow-web.html) · [`staging-flow-web-dark.html`](staging-flow-web-dark.html) | [`staging-flow-web.png`](staging-flow-web.png) · [`staging-flow-web-dark.png`](staging-flow-web-dark.png) |
| Usuario → API → RDS | Secuencia | [`staging-flow-api.html`](staging-flow-api.html) · [`staging-flow-api-dark.html`](staging-flow-api-dark.html) | [`staging-flow-api.png`](staging-flow-api.png) · [`staging-flow-api-dark.png`](staging-flow-api-dark.png) |
| Arranque de tarea Fargate | Proceso | [`staging-flow-task-startup.html`](staging-flow-task-startup.html) · [`staging-flow-task-startup-dark.html`](staging-flow-task-startup-dark.html) | [`staging-flow-task-startup.png`](staging-flow-task-startup.png) · [`staging-flow-task-startup-dark.png`](staging-flow-task-startup-dark.png) |
| Egress NAT / S3 endpoint | Flujograma | [`staging-flow-egress.html`](staging-flow-egress.html) · [`staging-flow-egress-dark.html`](staging-flow-egress-dark.html) | [`staging-flow-egress.png`](staging-flow-egress.png) · [`staging-flow-egress-dark.png`](staging-flow-egress-dark.png) |
| Terraform sobre staging | Proceso | [`staging-flow-terraform.html`](staging-flow-terraform.html) · [`staging-flow-terraform-dark.html`](staging-flow-terraform-dark.html) | [`staging-flow-terraform.png`](staging-flow-terraform.png) · [`staging-flow-terraform-dark.png`](staging-flow-terraform-dark.png) |

### Reglas del diagrama de ramas

- Tres carriles: `main`, `develop`, `feature/*`.
- `main` arriba, `develop` al medio, ramas de trabajo abajo.
- El tiempo corre de izquierda a derecha.
- Los merges son commits con dos padres: PR squash en `develop` y PR merge en `main`.
- Los tags de deploy van sobre el commit que dispara staging/prod.
- La sincronización `main → develop` se documenta en la leyenda como PR aparte; no se dibuja como
  una cuarta rama para no saturar el gráfico.

### Reglas del pipeline de despliegue

- Siete etapas: local, PR develop, merge develop, staging, PR main, merge main y prod.
- La etapa `Merge → develop` es focal; el resto usa tinta/muted.
- Muestra `Terraform`, `ECR` y el deploy a `ECS` como responsabilidades separadas.
- La Fase 4 se documenta como implementada y la Fase 5 como pendiente en los paneles inferiores.

### Reglas de la configuración de GitHub

- Tres grupos: repositorio, environments y workflows.
- Variables y secrets del repositorio se muestran como tarjetas separadas.
- `production` es el único environment con aprobación.
- Las flechas indican consumo de variables/secrets y protección por environment.

### Reglas de los flujos de staging

- Los requests se dibujan como diagramas de secuencia (actores arriba, tiempo hacia abajo).
- Los flujos de arranque y Terraform usan tarjetas de proceso numeradas.
- El ruteo de salida usa un flujograma con decisión `¿Destino S3?` y dos ramas.
- Todos usan los tokens del perfil `my-pets`, export 2x de 2560×1440 y variantes claro/oscuro.

### Reglas del flujo CI/CD de staging

- Fila superior: trigger → workflow `deploy-staging.yml` → ECR staging.
- Debajo del workflow: usuario IAM `my-pets-ci` y GitHub Secrets usados para autenticar.
- ECR muestra los dos repositorios y el tag `<sha>` común.
- La caja `Fase 4 · deploy ECS` muestra la actualización automática de task definitions y servicios
  ECS con el SHA del commit.
- Fila inferior: checks de PR (`backend.yml`, `frontend.yml`, `branch-guard.yml`).
