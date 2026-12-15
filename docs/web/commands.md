# Comandos — Frontend Vue/TS

Ejecutar desde `apps/web/`.

Desde la raíz del monorepo también hay atajos del Makefile: `make dev-web`, `make build-web`, `make lint-web` y `make type-check-web` (delegan en `pnpm --filter web`).

## Desarrollo

| Comando | Descripción |
|---|---|
| `pnpm dev` | Vite dev server en `:3000`, proxy `/api/*` → `:8080` |
| `pnpm build` | `run-p type-check "build-only"` |
| `pnpm type-check` | `vue-tsc --build` (**obligatorio** tras cambios `.ts`/`.vue`) |
| `pnpm lint:oxlint` | `oxlint . --fix` (ejecutar **primero**) |
| `pnpm lint:eslint` | `eslint . --fix --cache` (ejecutar **después**) |
| `pnpm preview` | Vista previa del build |
| `pnpm bundle-size` | Verifica el presupuesto del bundle (gzip; por defecto 300 KB) |

## Tests

> No hay tests frontend (Vitest no configurado).
