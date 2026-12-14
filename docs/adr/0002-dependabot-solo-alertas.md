# ADR-0002: Dependabot solo con alertas

- **Estado:** Aceptada
- **Fecha:** 2026-12-14
- **Decisores:** Andrés Felipe Perdomo
- **Relacionado:** ADR-0001 (flujo de ramas), `CONTRIBUTING.md`, `RUNBOOK.md`

## Contexto

El repositorio tiene dependencias en tres frentes:

- Go modules en `apps/api/go.mod` + `go.sum`.
- npm/pnpm en `package.json`, `apps/web/package.json` y `pnpm-lock.yaml`.
- Imágenes base en `apps/api/Dockerfile.aws` y `apps/web/Dockerfile.prod`.

Se activó Dependabot con **version updates** (`.github/dependabot.yml`, target `develop`) y
**security updates**. El primer escaneo abrió 7 PRs y sus ramas `dependabot/**`, incluyendo:

- un grupo de 10 dependencias Go que además subía el toolchain de Go 1.25.7 a 1.26.0;
- `zod 3 → 4`, un major que rompía el type-check;
- `node 22 → 26` y `alpine 3.20 → 3.25`, majors de imágenes base;
- actualizaciones menores de Actions y Vite.

El objetivo del proyecto es practicar despliegues AWS, no mantener automatización de dependencias.
Los PRs automáticos agregan ruido, consumen CI y mezclan cambios de seguridad con cambios de
toolchain. Además, el proyecto se inspira en `bodegatech`, que en su ADR-0021 eligió **solo alertas**
para no interferir con su flujo de ramas.

En este repositorio la rama por defecto es `develop`, así que los security updates sí podrían abrir
PRs contra una rama permitida. Aun así, se prefiere control manual: un major o un cambio de toolchain
no debe entrar sin revisión.

## Decisión

«Usamos Dependabot **solo para alertas**. No habilitamos security updates, no habilitamos version
updates y no mantenemos `.github/dependabot.yml`.»

Concretamente:

- Se elimina `.github/dependabot.yml`.
- Se desactiva *automated security fixes* en GitHub.
- Se mantienen *Dependabot alerts* activas en **Security → Dependabot alerts**.
- Las correcciones se hacen a mano en una rama `chore/deps-<paquete>` y siguen el flujo normal:
  PR a `develop`, checks `backend`/`frontend`, squash merge.
- El procedimiento operativo vive en `RUNBOOK.md` §3.10.

## Alternativas consideradas

| Alternativa | Pros | Contras | Por qué no |
|---|---|---|---|
| Alerts + security updates | Corrige vulnerabilidades con parche | PRs automáticos, majors sin contexto, consume CI | Ruido y poco control para un proyecto de práctica |
| Alerts + version updates con `target-branch: develop` | Mantenimiento periódico agrupado | PRs semanales, grupos que mezclan toolchain, CI constante | No era el objetivo; se prefiere revisar a mano |
| Renovate | Agrupación y reglas más finas | App de terceros con escritura, configuración extra | Sobredimensionado |
| **Solo alerts (elegida)** | Aviso temprano, cero ramas/PRs, cero CI, reversible | Sin arreglo automático; deuda manual | — |

## Consecuencias

**Positivas:**

- No se crean ramas `dependabot/**` ni PRs automáticos.
- No se consumen minutos de Actions por actualizaciones.
- Cada cambio de dependencia pasa por revisión y tests del flujo normal.
- Se evita que un major o un cambio de toolchain entre sin contexto.

**Negativas / deuda asumida:**

- Las alertas existentes (**76 al momento de la decisión, 11 críticas**) siguen abiertas hasta que se
  corrijan manualmente.
- No hay parches automáticos: hay que revisar el tablero de Security periódicamente.
- Las alertas solo cubren vulnerabilidades conocidas por GitHub Advisory Database; no detectan
  incompatibilidades, licencias ni versiones desactualizadas sin CVE.
- Las imágenes base de Docker no se actualizan solas.

**Neutras:**

- Si en el futuro se quiere volver a version updates, se agrega `.github/dependabot.yml` con
  `target-branch: develop` y se documenta la decisión.
- Las labels `dependencies`, `backend`, `frontend` y `ci` se conservan para PRs manuales.

## Referencias

- [Dependabot alerts](https://docs.github.com/en/code-security/dependabot/dependabot-alerts/about-dependabot-alerts)
- [Dependabot security updates](https://docs.github.com/en/code-security/concepts/supply-chain-security/dependabot-security-updates)
- [Referencia de `dependabot.yml`](https://docs.github.com/en/code-security/reference/supply-chain-security/dependabot-options-reference)
- `bodegatech` ADR-0021: alertas de Dependabot sin actualizaciones automáticas.
