# Estilo de los diagramas

Los diagramas se generan con [Diagram Design](https://github.com/cathrynlavery/diagram-design) y usan
un perfil de proyecto llamado **`my-pets`**, alineado con la paleta engineered-paper de
[`architecture.html`](architecture.html).

El repositorio incluye el marcador `.diagram-design` con `profile: my-pets`. El perfil completo vive
fuera del repo, en `~/.diagram-design/profiles/my-pets.md`; esta tabla permite recrearlo.

## Tokens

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

## Tipografía

| Rol | Familia | Uso |
|---|---|---|
| Título de página | Instrument Serif | H1 |
| Nombres | Geist | Nodos, leyendas, texto corrido |
| Técnico | Geist Mono | Ramas, tags, comandos, URLs |

En los diagramas generados con Diagram Design no se usa JetBrains Mono. La regla es: mono solo para
contenido técnico; los nombres van en Geist. El `architecture.html` existente conserva su propia
tipografía histórica.

## Archivos

| Archivo | Uso |
|---|---|
| [`gitflow.html`](gitflow.html) | Fuente editable, tema claro |
| [`gitflow-dark.html`](gitflow-dark.html) | Fuente editable, tema oscuro |
| [`gitflow.png`](gitflow.png) | Export 2x para README/CONTRIBUTING |
| [`gitflow-dark.png`](gitflow-dark.png) | Export 2x para modo oscuro |

Los PNG se exportan a **2560×1440** (2x sobre un `viewBox` de 1280×720). Si se cambia la paleta o el
contenido, se regeneran ambos HTML y ambos PNG; no se edita el PNG a mano.

## Reglas del diagrama de ramas

- Tres carriles: `main`, `develop`, `feature/*`.
- `main` arriba, `develop` al medio, ramas de trabajo abajo.
- El tiempo corre de izquierda a derecha.
- Los merges son commits con dos padres: PR squash en `develop` y PR merge en `main`.
- Los tags de deploy van sobre el commit que dispara staging/production.
- La sincronización `main → develop` se documenta en la leyenda como PR aparte; no se dibuja como
  una cuarta rama para no saturar el gráfico.
