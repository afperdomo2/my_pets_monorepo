# ADR-0004: Versionado y releases con semantic-release

- **Estado:** Aceptada
- **Fecha:** 2026-12-16
- **Decisores:** Andrés Felipe Perdomo
- **Relacionado:** ADR-0001 (flujo de ramas), `CONTRIBUTING.md`, `RUNBOOK.md`, `.releaserc.json`, `.github/workflows/release.yml`, `lefthook.yml`

## Contexto

El repositorio tenía un intento de releases con **release-please**, pero nunca generó tags ni
releases:

- El workflow se disparaba en `push` a `main`, pero el repositorio tiene `develop` como rama por
  defecto. Sin `target-branch: main`, la action leía la configuración y los commits de `develop`.
- Aunque se agregara `target-branch: main`, release-please propone un PR de release hacia `main`
  desde una rama propia; la protección de ramas exige que todo PR a `main` venga de `develop`
  (`only-from-develop`).
- Los checklists estaban inconsistentes: `docs/api/checklist.md` marcaba releases automáticos en
  una sección y los dejaba pendientes en otra; `docs/web/checklist.md` los tenía pendientes.
- No había tags, releases, `CHANGELOG.md` ni validación local de mensajes de commit.

Bodegatech ya resolvió el mismo problema con **semantic-release**: corre en `push` a `main`, crea
solo el tag y la GitHub Release con las notas, sin hacer commits ni PRs, y por lo tanto respeta las
ramas protegidas.

## Decisión

«Usamos **semantic-release** para versionar el monorepo con Semantic Versioning (`vX.Y.Z`). Al
mergear `develop → main`, el workflow crea el tag y la GitHub Release con las notas generadas desde
los Conventional Commits. No se edita ninguna versión a mano ni se commitea un `CHANGELOG.md`.»

Concretamente:

- `.releaserc.json` configura la rama `main`, `tagFormat: v${version}` y los plugins
  `commit-analyzer`, `release-notes-generator` y `github`.
- `.github/workflows/release.yml` se dispara en `push` a `main`, hace checkout con
  `fetch-depth: 0`, usa Node 22 y ejecuta `npx --yes semantic-release@25.0.9` con `GITHUB_TOKEN`.
  No usa secretos de AWS.
- La release base **`v1.0.0`** se creó manualmente en `main` para fijar el punto de partida; las
  siguientes releases son automáticas.
- Mapeo de commits: `fix` → PATCH, `feat` → MINOR, `feat!` o `BREAKING CHANGE` → MAJOR;
  `docs`, `test`, `ci`, `chore`, `refactor`, `perf`, `build` e `infra` no generan release.
- El hook `commit-msg` de Lefthook valida Conventional Commits antes de commitear.
- Se eliminan `release-please-config.json` y `.release-please-manifest.json`.
- Las notas y el historial de versiones viven en **GitHub Releases**; no se versiona un
  `CHANGELOG.md`.

## Alternativas consideradas

| Alternativa | Pros | Contras | Por qué no |
|---|---|---|---|
| release-please con `target-branch: main` | Ya estaba en el repo; changelog en PR | PR de release bloqueado por `only-from-develop`; requiere excepción en branch-guard o bypass; un merge extra por release | No encaja con la protección actual |
| `VERSION` + bump manual | Fácil de entender | Hay que acordarse; dos fuentes de verdad | No cumple “versión y changelog automáticos” |
| semantic-release con `CHANGELOG.md` commiteado | Changelog en el repo | Necesita commit/push a `main` protegido o bypass de protección | Contradice el flujo de solo PRs |
| Sin tags ni releases | Cero trabajo | No se sabe qué versión está publicada ni qué cambió | Es el problema a resolver |
| **semantic-release solo tags y GitHub Releases (elegida)** | Automático, respeta `main` protegido, sin secretos extra, probado en Bodegatech | Depende de Conventional Commits; el changelog vive en GitHub | — |

## Consecuencias

**Positivas:**

- Cada merge a `main` con cambios relevantes deja un tag `vX.Y.Z` y notas agrupadas por tipo de
  commit.
- No hace falta tocar la protección de ramas ni pedir aprobaciones adicionales.
- El workflow no toca AWS ni requiere secrets nuevos; solo `GITHUB_TOKEN`.
- Se alinea con el mecanismo que ya funciona en Bodegatech.

**Negativas / deuda asumida:**

- Un commit que no siga Conventional Commits no suma al cálculo de versión; el hook local lo mitiga
  pero se puede saltar con `--no-verify`.
- La release corre **después** del merge a `main`; si falla el workflow, el código ya está en main
  y hay que revisar logs y reintentar el job.
- No hay prereleases desde `develop`; solo se publica lo que llega a `main`.
- `apps/web/package.json` sigue en `0.0.0` y la API no expone todavía la versión en runtime; la
  versión oficial es el tag. Exponerla en `/health`, Docker y frontend queda como mejora futura.

## Referencias

- [semantic-release](https://semantic-release.gitbook.io/semantic-release/)
- [Conventional Commits](https://www.conventionalcommits.org/)
- [`../../CONTRIBUTING.md`](../../CONTRIBUTING.md)
- [`../../RUNBOOK.md`](../../RUNBOOK.md)
- Bodegatech: `docs/adr/0009-versionado-y-releases-con-semantic-release.md`
