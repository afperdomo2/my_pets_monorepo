# Flujo de GitHub

Este documento describe cómo se integran los cambios, qué checks corren y cómo está protegido el
repositorio. La guía para contribuir paso a paso está en [`../../CONTRIBUTING.md`](../../CONTRIBUTING.md).
El ciclo completo de despliegue, Terraform, GitHub Environments y secrets/variables está en
[`../deploy.md`](../deploy.md).

## Modelo de ramas

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../diagrams/gitflow-dark.png">
  <img src="../diagrams/gitflow.png" alt="Flujo de ramas: feature/* se integra a develop con PR squash; develop pasa a main con PR y only-from-develop; los merges disparan los workflows de staging o de producción.">
</picture>

*Fuente editable: [`../diagrams/gitflow.html`](../diagrams/gitflow.html).*

| Rama | Permanente | Recibe cambios | Checks obligatorios |
|---|---|---|---|
| `main` | Sí | Solo PR desde `develop` | `backend`, `frontend`, `only-from-develop` |
| `develop` | Sí | Solo PR | `backend`, `frontend` |
| `feat/*`, `fix/*`, `docs/*`, `test/*`, `chore/*`, `refactor/*`, `infra/*`, `hotfix/*` | No | Se crean desde `develop` y se eliminan al mergear | — |

- `develop` es la rama por defecto del repositorio.
- `main` es la rama de producción.
- Ninguna de las dos acepta push directo; GitHub rechaza el push con `GH006`.
- Un hotfix sigue el mismo camino: `hotfix/* → develop → main`.

## Flujo de un cambio

1. Crear la rama desde `develop`:

   ```bash
   git switch develop
   git pull
   git switch -c feat/mi-cambio
   ```

2. Pushear y abrir un PR **contra `develop`**:

   ```bash
   git push -u origin feat/mi-cambio
   gh pr create --base develop --fill
   ```

3. Esperar los checks `backend` y `frontend`.
4. Mergear con **squash** y borrar la rama:

   ```bash
   gh pr merge <n> --squash --delete-branch
   ```

5. Para promover a producción, abrir un PR `develop → main`:

   ```bash
   gh pr create --base main --head develop --fill
   ```

   Ese PR corre además `only-from-develop`, que falla si el origen no es `develop`.

6. Mergear con **merge commit** (no squash):

   ```bash
   gh pr merge <n> --merge
   ```

7. Sincronizar `develop` con `main`. Como `develop` está protegida, la sincronización también va por
   PR:

   ```bash
   gh pr create --base develop --head main \
     --title "chore: sincronizar develop con main" \
     --body "Sincroniza develop con el merge commit de main."
   ```

## Checks

| Check | Workflow | Qué valida |
|---|---|---|
| `backend` | `.github/workflows/backend.yml` | `go vet` + `go test -race` (handler + unit) + `govulncheck` informativo |
| `frontend` | `.github/workflows/frontend.yml` | lint + type-check + test + build + presupuesto de bundle |
| `gitleaks` | `.github/workflows/security.yml` | Escaneo de secretos en el historial de git |
| `only-from-develop` | `.github/workflows/branch-guard.yml` | El PR a `main` viene de `develop` |
| `Terraform Plan` | `.github/workflows/terraform-plan.yml` | Plan staging/prod; solo si cambia `infra/terraform/**`; no es required check |

Los checks `backend` y `frontend` corren en **todos los PR**, incluso si solo cambian documentos.
Así la protección de ramas no queda esperando un check que nunca se ejecutó. En `push` se mantienen
filtros `paths` para ahorrar minutos.

## Plantillas

| Archivo | Uso |
|---|---|
| `.github/PULL_REQUEST_TEMPLATE.md` | Checklist de PR |
| `.github/ISSUE_TEMPLATE/bug.yml` | Reporte de bug |
| `.github/ISSUE_TEMPLATE/feature.yml` | Propuesta de mejora |
| `.github/ISSUE_TEMPLATE/config.yml` | Links a README, CONTRIBUTING y RUNBOOK |

GitHub aplica la plantilla de PR al abrir un PR desde la web. Si se abre desde la CLI, el cuerpo se
puede pasar con `--body` o `--body-file`.

## Protección de ramas

La protección vive en GitHub, no en Git. Para recrearla:

```bash
# main: PR obligatorio, 0 aprobaciones (mantenedor único), rama al día
gh api --method PUT repos/afperdomo2/my_pets_monorepo/branches/main/protection --input - <<'JSON'
{
  "required_status_checks": {
    "strict": true,
    "contexts": ["backend", "frontend", "only-from-develop"]
  },
  "enforce_admins": true,
  "required_pull_request_reviews": {
    "dismiss_stale_reviews": false,
    "require_code_owner_reviews": false,
    "required_approving_review_count": 0
  },
  "restrictions": null,
  "allow_force_pushes": false,
  "allow_deletions": false,
  "required_conversation_resolution": true
}
JSON

# develop: PR obligatorio, sin exigir rama al día
gh api --method PUT repos/afperdomo2/my_pets_monorepo/branches/develop/protection --input - <<'JSON'
{
  "required_status_checks": {
    "strict": false,
    "contexts": ["backend", "frontend"]
  },
  "enforce_admins": true,
  "required_pull_request_reviews": {
    "dismiss_stale_reviews": false,
    "require_code_owner_reviews": false,
    "required_approving_review_count": 0
  },
  "restrictions": null,
  "allow_force_pushes": false,
  "allow_deletions": false,
  "required_conversation_resolution": true
}
JSON
```

> `required_approving_review_count: 0` es deliberado: con un solo mantenedor, exigir una aprobación
> bloquearía el merge porque GitHub no permite autoaprobar. Si se suma otro mantenedor, subirlo a 1.

## Dependabot

Dependabot está configurado **solo con alertas**:

- No hay `.github/dependabot.yml`.
- No se crean ramas `dependabot/**` ni PRs automáticos.
- Las alertas se ven en **Security → Dependabot alerts**.
- Las correcciones se hacen a mano en una rama `chore/deps-*` y siguen el flujo normal.

Ver [`../adr/0002-dependabot-solo-alertas.md`](../adr/0002-dependabot-solo-alertas.md) y
[`../../RUNBOOK.md`](../../RUNBOOK.md) §3.10.

## Problemas frecuentes

| Síntoma | Causa / solución |
|---|---|
| Un check queda “Expected” y no corre | El workflow no se disparó por `paths` o el nombre del job no coincide con el contexto requerido. |
| No puedo pushear a `develop` | Es una rama protegida: abrí un PR. |
| Un PR a `main` falla `only-from-develop` | El origen no es `develop`; abrí el PR contra `develop` y promové después. |
| Dependabot no abre PRs | Es intencional: solo alertas. |
| El PR de sincronización `main → develop` no tiene diff | Es normal: solo alinea el historial; los checks igual corren. |

## Referencias

- [`../../CONTRIBUTING.md`](../../CONTRIBUTING.md)
- [`../../RUNBOOK.md`](../../RUNBOOK.md)
- [`../adr/0001-flujo-de-ramas-develop-main.md`](../adr/0001-flujo-de-ramas-develop-main.md)
- [`../adr/0002-dependabot-solo-alertas.md`](../adr/0002-dependabot-solo-alertas.md)
- [`../deploy.md`](../deploy.md)
