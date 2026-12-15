# Comandos — Frontend Vue/TS

Ejecutar desde `apps/web/`.

Desde la raíz del monorepo también hay atajos del Makefile: `make dev-web`, `make build-web`, `make lint-web`, `make type-check-web` y `make test-web` (delegan en `pnpm --filter web`).

## Desarrollo

| Comando | Descripción |
|---|---|
| `pnpm dev` | Vite dev server en `:3000`, proxy `/api/*` → `:8080` |
| `pnpm build` | `run-p type-check "build-only"` |
| `pnpm type-check` | `vue-tsc --build` (**obligatorio** tras cambios `.ts`/`.vue`) |
| `pnpm test` | Vitest en modo run (lógica pura, sin jsdom) |
| `pnpm test:watch` | Vitest en modo watch |
| `pnpm lint:oxlint` | `oxlint . --fix` (ejecutar **primero**) |
| `pnpm lint:eslint` | `eslint . --fix --cache` (ejecutar **después**) |
| `pnpm preview` | Vista previa del build |
| `pnpm bundle-size` | Verifica el presupuesto del bundle (gzip; por defecto 300 KB) |

## Tests

Vitest configurado con entorno `node` (sin jsdom) para lógica pura. Los tests viven junto a los
módulos como `src/utils/*.test.ts` y usan el alias `@/`.

```bash
pnpm test          # ejecuta Vitest una vez
pnpm test:watch    # modo watch
```

- Configuración: `vitest.config.ts` (alias `@`, `environment: 'node'`, include `src/**/*.test.ts`).
- Cobertura actual: `src/utils/date.ts`, `src/utils/formatters.ts` y `src/utils/pet.ts`.
- El CI (`frontend.yml`) y el hook `test-web` de Lefthook ejecutan `pnpm --filter web test`.
