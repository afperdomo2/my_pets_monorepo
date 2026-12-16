# ADR-0003: Stack de frontend — Vue 3, Pinia, TanStack Query y Vue Router

- **Estado:** Aceptada
- **Fecha:** 2026-12-15
- **Decisores:** Andrés Felipe Perdomo
- **Relacionado:** `docs/web/architecture.md`, `docs/web/conventions.md`, `apps/web/package.json`

## Contexto

El frontend es una SPA que consume una API REST propia (`/api/v1`) con sesión por cookies
HttpOnly. La aplicación tiene vistas autenticadas (mascotas, vacunas, exámenes, reportes,
administración de usuarios y catálogo de salud) y un flujo de setup inicial público. El
mantenedor es único y el proyecto es un portafolio de práctica: se prioriza claridad, tipado
estricto y poca maquinaria.

Las decisiones a tomar son:

- framework de UI y build;
- manejo de estado global frente a estado del servidor;
- enrutamiento y carga de vistas;
- validación de formularios.

## Decisión

«Usamos Vue 3 con `<script setup lang="ts">`, Vite como bundler, Vue Router con history mode y
lazy loading por ruta, Pinia solo para estado de sesión y UI, TanStack Vue Query para estado del
servidor, y Zod + vee-validate para formularios.»

Concretamente:

- **Vue 3 + TypeScript** con Composition API y SFCs `<script setup lang="ts">`.
- **Vite 7** como dev server y bundler; el plugin de devtools se usa solo en desarrollo.
- **Vue Router 5** con `createWebHistory`, rutas declarativas, `component: () => import(...)` en
  todas las vistas no iniciales, guards globales para sesión, setup y rol de sistema.
- **Pinia** para lo estrictamente global y local al cliente:
  - `auth`: usuario, estado de sesión y `initSession()` ejecutado antes de `app.mount()`.
  - `ui`: estado de interfaz compartido.
- **TanStack Vue Query** para estado remoto: `useQuery`/`useMutation` en `composables/`, con
  `staleTime` de 1 minuto, `gcTime` de 5 minutos, `retry: 1` y sin refetch al enfocar la ventana.
- **Capa de servicios** (`src/services/`): llamadas HTTP con `fetch`, `credentials: 'include'` y
  `BASE_URL = '/api/v1'` centralizado en `http.ts`.
- **Zod + vee-validate** en `src/schemas/` para validación de formularios con mensajes junto al
  campo.
- **Sin SSR/SSG**: es una aplicación autenticada detrás de login; el SEO no es un objetivo y el
  primer render depende de la sesión.

## Alternativas consideradas

| Alternativa | Pros | Contras | Por qué no |
|---|---|---|---|
| React + Vite | Ecosistema amplio | Más decisiones de librerías y boilerplate; el equipo ya usa Vue | Vue tiene mejor integración SFC + TS para este tamaño |
| Next.js / Nuxt con SSR | SEO y primera carga | El producto vive tras login; añade servidor Node y complejidad de auth por cookies | SSR no aporta valor real aquí |
| Vuex | Oficial en Vue 2 | API más verbosa, sin Composition API | Pinia es el estándar actual en Vue 3 |
| Estado del servidor en Pinia | Un solo lugar de estado | Duplica caché, invalidación y loading/error a mano | TanStack Query resuelve caché, retry e invalidación |
| Vue Router sin lazy loading | Menos archivos | Bundle inicial más grande | El code splitting por ruta ya reduce el JS inicial |
| **Vue + Pinia + TanStack Query + Router (elegida)** | Stack oficial, liviano, tipado y con separación clara UI/datos | Dos modelos mentales: estado cliente vs servidor | — |

## Consecuencias

**Positivas:**

- La vista no conoce cómo se obtiene la información: composable → servicio → HTTP.
- El estado del servidor no se duplica en stores; TanStack Query maneja caché e invalidación.
- El tipado es estricto (`vue-tsc`) y los contratos TS reflejan las structs Go.
- Las rutas cargan solo lo necesario y el guard centraliza sesión, setup y rol.
- La sesión vive en cookies HttpOnly, no en `localStorage`.

**Negativas / deuda asumida:**

- Sin SSR no hay SEO por ruta ni primera carga con HTML renderizado; aceptado por el modelo de
  producto.
- TanStack Query agrega un modelo adicional frente a stores tradicionales.
- No hay tests de frontend configurados todavía; Ver `docs/web/commands.md`.
- Los textos de UI están en español hardcodeados; internacionalizar queda pendiente.

**Neutras:**

- Si en el futuro se necesita SSR o SEO público, se evalúa migrar a Nuxt o agregar prerender para
  rutas públicas, revisando antes esta decisión.

## Referencias

- [`../web/architecture.md`](../web/architecture.md) — diagrama de componentes y rutas.
- [`../web/conventions.md`](../web/conventions.md) — convenciones de componentes, stores y HTTP.
- [`../web/pitfalls.md`](../web/pitfalls.md) — pitfalls conocidos.
- [`../../apps/web/src/router/index.ts`](../../apps/web/src/router/index.ts) — definición de rutas.
- [`../../apps/web/src/main.ts`](../../apps/web/src/main.ts) — bootstrap y plugins.
