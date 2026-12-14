## Resumen

<!-- Qué cambia y por qué. Enlazá el issue si existe: Closes #123 -->

> Si este PR va a `main`, su rama de origen debe ser `develop`. El check `only-from-develop` lo exige.

## Tipo de cambio

- [ ] `feat` — funcionalidad nueva
- [ ] `fix` — corrección de bug
- [ ] `docs` — documentación
- [ ] `test` — tests
- [ ] `refactor` — cambio interno sin alterar comportamiento
- [ ] `chore` / `ci` — build, dependencias, configuración
- [ ] `infra` — Terraform / AWS

## Cómo probarlo

<!-- Pasos para verificar el cambio. Si hay UI, incluí capturas. -->

1.
2.

## Checklist

- [ ] `make test-api` en verde (o explico por qué no aplica).
- [ ] `pnpm --filter web lint` y `pnpm --filter web type-check` en verde (o explico por qué no aplica).
- [ ] Si el PR va a `main`, viene de `develop`.
- [ ] La lógica nueva trae su test.
- [ ] Si cambié infraestructura: `terraform fmt -check`, `terraform validate` y revisé el `plan`.
- [ ] Actualicé la documentación afectada (`README.md`, `docs/`, `RUNBOOK.md`).
- [ ] No incluí secretos (`.env`, `*.tfvars`, claves, dumps, access keys).
- [ ] El CI está en verde.

## Impacto y rollback

<!-- ¿Qué se despliega? ¿Requiere migración, variables nuevas o cambios en AWS? ¿Cómo se revierte? -->

## Notas para el revisor

<!-- Decisiones, riesgos, deuda asumida o partes que conviene mirar con lupa. -->
