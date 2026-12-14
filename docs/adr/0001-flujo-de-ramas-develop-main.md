# ADR-0001: Flujo de ramas `develop` → `main`

- **Estado:** Aceptada
- **Fecha:** 2026-12-14
- **Decisores:** Andrés Felipe Perdomo
- **Relacionado:** `CONTRIBUTING.md`, `docs/github/workflows.md`, `.github/workflows/branch-guard.yml`

## Contexto

El repositorio tenía una sola rama permanente (`main`) y los cambios se pusheaban directamente. Con
un solo mantenedor era cómodo, pero no había una barrera entre el trabajo en curso y la rama que se
despliega. Además, el proyecto va a tener dos entornos:

- `develop` para integración y staging.
- `main` para producción.

Se quiere que ningún cambio llegue a `main` sin pasar por un Pull Request, que los tests corran antes
de integrar y que la promoción a producción sea explícita. El mantenedor es único, así que no se
quieren aprobaciones cruzadas que bloqueen el trabajo.

## Decisión

«Hay dos ramas permanentes: `develop` como integración y rama por defecto, y `main` como producción.
**Ambas reciben cambios solo por PR.** A `main` solo se entra por PR desde `develop`.»

Flujo:

```
feature/* ──PR (squash)──► develop ──PR (merge commit)──► main
hotfix/*  ──PR (squash)──►    ▲                            │
                              └── PR de sincronización ────┘
```

Reglas concretas:

- **`develop`**: solo PR; sin push directo, sin force push ni borrado. Checks: `backend` y
  `frontend`. `strict: false`.
- **`main`**: solo PR desde `develop`; sin push directo, sin force push ni borrado. Checks:
  `backend`, `frontend` y `only-from-develop`. `strict: true`.
- **Guard**: `.github/workflows/branch-guard.yml` falla si un PR a `main` no viene de `develop`.
  GitHub no permite restringir la rama de origen por configuración; se hace con CI.
- **CI en PRs**: se quitaron los `paths` del evento `pull_request` para que los checks siempre se
  ejecuten y puedan ser obligatorios. En `push` se mantienen para ahorrar minutos.
- **Merge**: squash de `feature/*` a `develop`; merge commit de `develop` a `main`.
- **Hotfix**: pasa por `develop`; no hay excepciones al guard.
- **Sincronización**: tras cada promoción, `develop` se actualiza con `main` mediante un PR
  `main → develop`, porque `develop` también está protegida.
- **Aprobaciones**: 0 requeridas. GitHub no permite autoaprobar y el mantenedor es único. Si se suma
  otro mantenedor, se sube a 1.

La configuración de protección y los comandos para recrearla están en
[`../github/workflows.md`](../github/workflows.md).

## Alternativas consideradas

| Alternativa | Pros | Contras | Por qué no |
|---|---|---|---|
| Trunk-based: `feature/* → main` | Menos pasos, una sola rama | `main` recibe cambios continuamente; sin colchón de integración | Se busca una rama estable separada |
| `develop` con push directo (estilo bodegatech) | Menos fricción para el mantenedor | No hay revisión ni checks obligatorios antes de integrar | Se pidió que `develop` también reciba solo PR |
| Git Flow completo (`release/*`, `hotfix/*` permanentes) | Muy estructurado | Demasiada ceremonia para un mantenedor único | Sobredimensionado |
| Squash de `develop` a `main` | Historia lineal en `main` | `develop` deja de ser ancestro; el siguiente PR arrastra commits viejos | Ruido en las promociones |
| **`develop` + `main` con PR y guard (elegida)** | `main` estable y auditable; tests bloquean la promoción; staging y production separados | Un paso extra; CI corre en todo PR; sincronización por PR | — |

## Consecuencias

**Positivas:**

- `main` queda siempre verde y auditable.
- Los tests bloquean la integración y la promoción.
- El origen del PR a `main` queda verificado por CI, no por disciplina.
- `develop` es la rama por defecto, así que los PR de trabajo apuntan al lugar correcto.

**Negativas / deuda asumida:**

- La protección no se versiona en Git: vive en GitHub. Los comandos para recrearla están en
  `docs/github/workflows.md`.
- Todo PR ejecuta `backend` y `frontend`, incluso si solo cambia documentación. Son minutos de CI.
- La sincronización `main → develop` requiere un PR extra.
- `main` acumula merge commits de promoción.
- Un admin puede desactivar la protección manualmente. La regla disuade y protege del error, no de
  una decisión deliberada.

**Neutras:**

- `develop` no despliega producción; el deploy de staging y production se implementa en las fases de
  AWS/Terraform.
- Las ramas de trabajo se eliminan al mergear (`delete_branch_on_merge: true`).

## Referencias

- [`../../CONTRIBUTING.md`](../../CONTRIBUTING.md) — flujo y checklist.
- [`../github/workflows.md`](../github/workflows.md) — checks, plantillas y protección.
- [`../../RUNBOOK.md`](../../RUNBOOK.md) — operación y sincronización.
