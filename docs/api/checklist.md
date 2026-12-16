# ✅ Checklist — Backend y APIs

> Fuente: [Backend y APIs — Notion](https://app.notion.com/p/Backend-y-APIs-checklist-42263804272e8009ba99e365a4205029)
> Estados: `- [ ]` pendiente · `- [x]` hecho

## 📚 1. Documentación

- [x] 🟢 README con el "qué" en 2 líneas — qué problema resuelve y para quién.
- [x] 🟢 CONTRIBUTING.md — cómo contribuir y qué esperar del proceso.
- [x] 🟢 "Definition of Done" — cuándo está terminado, por escrito.
- [x] 🔵 Diagrama de arquitectura (C4 o Mermaid) — componentes y cómo se hablan.
- [x] 🔵 ADRs — decisiones técnicas y su porqué, en notas cortas.
- [x] 🔵 RUNBOOK.md — qué hacer si el servicio falla.
- [x] 🔵 Badges — estado de CI, cobertura y licencia de un vistazo. _(CI y licencia; cobertura pendiente de Codecov)_
- [x] 🔵 README con capturas o GIF — muestra el flujo funcionando (Swagger, Postman o CLI). _(flujo CLI con curl y Swagger documentados en README)_
- [x] 🟣 README en inglés o bilingüe — más alcance. _(README.en.md)_

## 🔌 2. Diseño de la API

- [ ] 🟢 Rutas REST por recurso — plural, sin verbos, sin barra final, anidación de un nivel.
- [x] 🟢 Status HTTP semántico — 201+Location al crear, 204 al borrar, 409/412/422/429 al fallar; nunca 200 con error. _(201+Location y DELETE 204 aplicados; 400/401/403/404/409/500 semánticos)_
- [ ] 🟢 DTOs separados de la entidad — no exponer el modelo ni bindear el request a la entidad (mass assignment).
- [ ] 🟢 Errores estándar (RFC 9457) — un solo formato JSON para todos.
- [x] 🟢 Validación estricta de entrada — rechazar por defecto. _(binding tags + DisallowUnknownFields global + límite de body)_
- [ ] 🟢 Paginación, filtros y ordenamiento — mismos nombres en cada recurso.
- [x] 🟢 Límite de body y timeouts — una petición lenta no agota recursos. _(timeouts HTTP configurados + límite de body de 1 MiB con 413)_
- [x] 🟢 AuthN/AuthZ documentadas — JWT, OAuth2 o API key con scopes.
- [ ] 🟢 Ejemplos request/response — camino feliz y errores comunes.
- [x] 🔵 OpenAPI generado desde el código — el spec no se desincroniza.
- [x] 🔵 Colección Postman / Bruno / .http — con variables por entorno.
- [ ] 🔵 Envelope único — mismo sobre {data, meta} en éxito y {error} en fallo, en todos los endpoints. _(pendiente: cambio de contrato transversal FE/BE)_
- [x] 🔵 Convenciones de campos — snake_case, fechas ISO 8601 UTC y dinero en unidad mínima, nunca float.
- [x] 🔵 Versionado (/v1/...) y política de deprecación — la versión mayor en la ruta y un plan para apagarla. _(/api/v1 y política en docs/api/conventions.md)_
- [x] 🔵 Idempotency keys en POST — reintentar sin duplicar el efecto. _(middleware Idempotency en memoria; TTL 10 min)_
- [ ] 🔵 Concurrencia optimista — ETag + If-Match; conflicto → 412 o 409.
- [x] 🔵 Rate limiting y CORS — limitar abuso y orígenes permitidos. _(CORS restringido a FRONTEND_URL + RateLimit 120 req/min por IP en /api/v1)__
- [ ] 🟣 Paginación por cursor — cursor opaco, per_page con máximo duro y orden estable por defecto.
- [ ] 🟣 Linter de OpenAPI (Spectral) — buenas prácticas, no solo JSON válido.
- [ ] 🟣 Breaking changes en PR (oasdiff) — avisa antes de romper.
- [ ] 🟣 Webhooks con firma — entregas firmadas, reintentos con backoff y consumidor idempotente.

## 🧪 3. Testing

- [x] 🟢 Pruebas unitarias — lógica aislada y rápidas.
- [x] 🟢 Integración con Testcontainers — dependencias reales en Docker.
- [x] 🟢 Pruebas de humo post-deploy — ¿arranca y responde?
- [x] 🟢 Datos deterministas y tests aislados — cada uno crea sus datos, sin fallos aleatorios.
- [ ] 🔵 Pruebas de contrato — el spec y la implementación coinciden.
- [ ] 🔵 Pruebas E2E — un flujo completo como el usuario.
- [x] 🔵 Concurrencia (race detector) — si hay hilos o workers.
- [ ] 🔵 Autorización (BOLA/IDOR) — A no lee los datos de B.
- [ ] 🔵 Cobertura (Codecov) — tendencia, no meta absoluta.
- [x] 🔵 Probar idempotencia — mismo Idempotency-Key devuelve la misma respuesta, sin duplicados. _(test de middleware Idempotency)_
- [ ] 🟣 Carga y estrés (k6) — límites y punto de degradación.
- [ ] 🟣 Fuzzing — entradas aleatorias para encontrar crashes.
- [ ] 🟣 Mutación — ¿los tests detectan los errores?
- [ ] 🟣 DAST con OWASP ZAP — la app en ejecución, desde fuera.

## ⚙️ 4. CI/CD

- [x] 🟢 CI: lint + test + build — cada push se valida solo.
- [x] 🟢 Branch protection — PR con CI en verde y revisión.
- [ ] 🟢 Pre-commit hooks — lint, formato y gitleaks antes de commitear.
- [x] 🔵 Publicar imagen (GHCR/ECR) — se despliega lo que se probó.
- [x] 🔵 Deploy a staging — validar antes de producción.
- [ ] 🔵 OIDC del CI al cloud — credenciales temporales, sin claves fijas.
- [x] 🔵 Aprobación manual en prod — staging va solo; prod espera.
- [x] 🔵 Rollback documentado — volver atrás, y probarlo alguna vez. _(RUNBOOK §2.7 y docs/deploy §7; circuit breaker de ECS con rollback automático)_
- [x] 🔵 Conventional Commits + releases — versión y changelog automáticos. _(semantic-release en release.yml)_
- [x] 🟣 Caché de dependencias y capas — CI más rápido. _(cache de Go/pnpm y cache GHA de capas Docker)_
- [ ] 🟣 SBOM y firma de imagen — qué lleva y quién la construyó.

## 🔐 5. Seguridad (DevSecOps)

- [ ] 🟢 Dependabot alerts revisadas — sin PRs automáticos; correcciones manuales en una rama normal.
- [x] 🟢 gitleaks — secretos fuera del código y del historial.
- [x] 🟢 .env.example + Secrets — variables documentadas, valores nunca.
- [x] 🔵 Trivy — CVEs en la imagen y en las dependencias. _(Trivy fs y config en security.yml; ECR scan on push + govulncheck)_
- [x] 🔵 SAST — CodeQL, Semgrep o gosec sobre el código. _(CodeQL para Go y TypeScript en codeql.yml)_
- [x] 🔵 Mínimo privilegio — solo lo necesario, nada de admin.
- [x] 🔵 Headers de seguridad — HSTS, CSP y nosniff. _(HSTS vía CloudFront en prod; CSP y nosniff en API y nginx)_
- [x] 🔵 Access token corto + refresh rotativo — revocable al reuso. _(access 20 min; refresh 20 días con jti, hash en Postgres y detección de reuso que revoca todas las sesiones)_
- [ ] 🔵 RBAC/ABAC — permisos en cada endpoint, no en el frontend.
- [x] 🔵 OWASP API Top 10 — checklist antes de cerrar el proyecto. _(revisión documentada en docs/api/security.md)_
- [x] 🔵 SECURITY.md — cómo reportar una vulnerabilidad y con qué SLA de respuesta.
- [x] 🟣 Escaneo de IaC (tfsec/Checkov) — Terraform inseguro. _(Trivy config sobre infra/terraform)_

## 📊 6. Observabilidad

- [x] 🟢 Logs sin PII — ni emails, ni IPs, ni tokens. _(se quitaron IP del request log, email del seed y detalle crudo del error de readiness)_
- [x] 🟢 /health y /ready — vive / puede recibir tráfico.
- [x] 🟢 Graceful shutdown — terminar lo en curso antes de salir.
- [x] 🟢 request-id/trace-id — reconstruir una petición completa.
- [ ] 🔵 OpenTelemetry — métricas, logs y trazas con un SDK.
- [ ] 🔵 Prometheus — RED por endpoint, USE en recursos.
- [ ] 🔵 Loki — logs JSON con campos consultables.
- [x] 🔵 Grafana versionado — dashboards como código, en el repo. _(equivalente CloudWatch: dashboard y alarmas definidos en Terraform, sin Grafana)_
- [x] 🔵 Alertas básicas — error rate, latencia y caídas. _(CloudWatch: 5xx, latencia ALB, hosts no saludables, CPU/mem ECS y RDS)_
- [ ] 🔵 Error tracking — Sentry agrupa excepciones con contexto.
- [ ] 🟣 Tempo — trazas de una petición entre servicios.
- [x] 🟣 SLIs/SLOs — objetivo numérico y error budget. _(disponibilidad 99.5%, latencia < 1.5 s y error budget documentados en RUNBOOK §7.1)_

## 🐳 7. Contenedores y entorno local

- [x] 🟢 Multi-stage — compila en una etapa y ejecuta en otra.
- [x] 🟢 No root + imagen mínima — distroless o alpine. _(API alpine + USER app; web nginx-unprivileged)_
- [x] 🟢 .dockerignore — no copiar node_modules, .git ni secretos.
- [x] 🟢 docker-compose — todo el stack local con un comando.
- [x] 🔵 Solo lectura, sin escalada — menos superficie de ataque. _(readonlyRootFilesystem en API ECS; read_only y no-new-privileges en Compose)_
- [x] 🔵 HEALTHCHECK — el contenedor informa si está sano.
- [ ] 🟣 Imágenes por digest — build reproducible.

## ☁️ 8. Cloud (AWS u otro proveedor)

- [x] 🔵 Terraform (o OpenTofu) — infraestructura versionada, con destroy para apagar lo que no uses.
- [x] 🔵 Contenedor gestionado + BD — ECS Fargate, Cloud Run…
- [x] 🔵 Secretos en gestor dedicado — Secrets Manager o Vault.
- [x] 🔵 Presupuesto con alerta — AWS Budgets avisa antes. _(my-pets-monthly-budget en prod con avisos 50/80/100 % y forecast)_
- [x] 🔵 Estado remoto — tfstate en S3 + lock, o Terraform Cloud.
- [x] 🔵 Un stack por entorno — dev, staging y prod separados. _(local con Docker Compose; staging y prod con roots y state de Terraform separados)_
- [x] 🟣 LocalStack — emulador local de AWS, sin gastar. _(no aplica: se usa Docker Compose para local y AWS real para staging/prod)_

## ☸️ 9. Kubernetes

> No aplica: el despliegue productivo usa ECS Fargate (ver `infra/terraform/modules/ecs`).

- [ ] 🟣 Cluster local — kind o minikube, sin pagar.
- [ ] 🟣 Manifiestos base — Deployment, Service, Ingress, ConfigMap.
- [ ] 🟣 Probes y requests/limits — cuándo reiniciar y cuánto reservar.
- [ ] 🟣 HPA, PDB y NetworkPolicy — escala, disponibilidad y tráfico.
- [ ] 🟣 Helm o Kustomize — sin duplicar manifiestos por entorno.
- [ ] 🟣 GitOps con Argo CD — el cluster se sincroniza desde Git.
- [ ] 🟣 Namespaces y ResourceQuota — separar y acotar consumo.
- [ ] 🟣 Secretos y TLS — External Secrets y cert-manager.

## 🗄️ 10. Datos y entornos

- [ ] 🟢 Migraciones versionadas con rollback — el esquema evoluciona y se puede revertir.
- [x] 🟢 Seeds — datos de ejemplo reproducibles.
- [x] 🟢 Config por entorno — 12-factor, dev/staging/prod con los mismos procesos.
- [x] 🟢 Makefile o Taskfile — make test, make run, make deploy.
- [x] 🔵 Pooling de conexiones — reutilizar, no abrir una por petición.
- [x] 🔵 Prevención de N+1 — Preload/JOIN y verificar queries por request en los listados. _(GET /users usa CountByOwners en una consulta agregada; listados con Preload/JOIN)_
- [x] 🔵 Backup y restore probado — restaurar también se prueba. _(script scripts/test-db-restore.sh ejecutado; RPO/RTO en RUNBOOK §5)_
- [ ] 🔵 Datos anonimizados — fuera de producción, nunca datos reales.
- [x] 🟣 Índices revisados — EXPLAIN ANALYZE a las consultas lentas. _(índices compuestos y guía EXPLAIN en docs/api/indices.md)_

## 🧰 11. Higiene del repositorio

- [x] 🟢 .gitignore — sin binarios, dependencias ni .env.
- [x] 🟢 LICENSE — sin licencia, nadie puede usarlo legalmente.
- [x] 🟢 Historial limpio — sin secretos ni datos personales.
- [x] 🔵 .editorconfig — mismo indentado y fin de línea.
- [x] 🔵 Plantillas de issue y PR — qué información hace falta.
- [x] 🔵 Releases + CHANGELOG con SemVer — versión y notas generadas de los commits. _(GitHub Releases vía semantic-release; tags `vX.Y.Z` sin `CHANGELOG.md` en el repo)_
- [ ] 🟣 CODEOWNERS — quién revisa cada carpeta.
- [x] 🟣 .gitattributes — saltos de línea iguales en todo SO.
