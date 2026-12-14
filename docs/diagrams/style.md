# Estilo de los diagramas

El repositorio usa dos generadores:

- **Arquitectura** — [stack-diagram](https://github.com/caru-ini/stack-diagram), con el tema
  engineered-paper: fondo de papel cuadriculado, logos oficiales en tiles, grupos etiquetados y
  flechas ortogonales con labels mono.
- **Flujo de ramas** — [Diagram Design](https://github.com/cathrynlavery/diagram-design), con el
  perfil de proyecto **`my-pets`**.

## Arquitectura (stack-diagram)

| Entorno | Fuente editable | PNG claro | PNG oscuro |
|---|---|---|---|
| Local | [`architecture-local.html`](architecture-local.html) | [`architecture-local.png`](architecture-local.png) | [`architecture-local-dark.png`](architecture-local-dark.png) |
| Staging | [`architecture-staging.html`](architecture-staging.html) | [`architecture-staging.png`](architecture-staging.png) | [`architecture-staging-dark.png`](architecture-staging-dark.png) |
| Prod | [`architecture.html`](architecture.html) | [`architecture.png`](architecture.png) | [`architecture-dark.png`](architecture-dark.png) |

Cada HTML es autocontenido: fuentes, iconos y estilos van embebidos como data URIs. El tema oscuro
se renderiza con `data-theme="dark"` sobre el mismo HTML; no hay una fuente oscura separada.

Los PNG se generan con Chromium headless a 2x:

- Local: **2000×1080** (`1000×540`).
- Staging y prod: **2560×1440** (`1280×720`).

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

## Flujo de ramas (Diagram Design)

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
| [`gitflow.html`](gitflow.html) | Fuente editable, tema claro |
| [`gitflow-dark.html`](gitflow-dark.html) | Fuente editable, tema oscuro |
| [`gitflow.png`](gitflow.png) | Export 2x para README/CONTRIBUTING |
| [`gitflow-dark.png`](gitflow-dark.png) | Export 2x para modo oscuro |

### Reglas del diagrama de ramas

- Tres carriles: `main`, `develop`, `feature/*`.
- `main` arriba, `develop` al medio, ramas de trabajo abajo.
- El tiempo corre de izquierda a derecha.
- Los merges son commits con dos padres: PR squash en `develop` y PR merge en `main`.
- Los tags de deploy van sobre el commit que dispara staging/prod.
- La sincronización `main → develop` se documenta en la leyenda como PR aparte; no se dibuja como
  una cuarta rama para no saturar el gráfico.
