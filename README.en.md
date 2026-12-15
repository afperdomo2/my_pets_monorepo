# My Pets Monorepo (English)

Pet health and wellness manager: Go 1.25 + Gin + GORM REST API and a Vue 3 + Vite + TypeScript SPA, deployed with Terraform on AWS ECS Fargate + RDS + CloudFront.

> Documentación principal en español: [README.md](README.md).

## Quick start

```bash
pnpm install
cp .env.example .env          # fill local values
make docker-dev               # Postgres + API + frontend
# or for hot reload:
make dev-api                  # API :8080
pnpm dev                      # Vite :3000
```

## Key documents

- [Architecture](docs/architecture.md)
- [Deployment](docs/deploy.md)
- [Runbook](RUNBOOK.md)
- [API conventions](docs/api/conventions.md)
- [Frontend architecture](docs/web/architecture.md)
- [Accessibility checklist](docs/web/checklist.md)

## Common commands

| Command | Description |
|---|---|
| `make test-api` / `make test-api-integration` | Backend unit/handler and Testcontainers repo tests |
| `pnpm --filter web test` / `type-check` / `lint` | Frontend tests, types and lint |
| `make tf-validate` | Validate Terraform |
| `make tf-plan-staging` / `make tf-plan-prod` | Terraform plans (AWS credentials required) |

## License

MIT — see [LICENSE](LICENSE).
