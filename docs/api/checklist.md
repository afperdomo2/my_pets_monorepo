# ✅ Checklist — Backend y APIs

> Fuente: [Backend y APIs — Notion](https://app.notion.com/p/Backend-y-APIs-checklist-42263804272e8009ba99e365a4205029)
> Estados: `- [ ]` pendiente · `- [x]` hecho

## 📚 1. Documentación

- [ ] 🟢 README con el "qué" en 2 líneas — qué problema resuelve y para quién.
- [ ] 🟢 CONTRIBUTING.md — cómo contribuir y qué esperar del proceso.
- [ ] 🟢 "Definition of Done" — cuándo está terminado, por escrito.
- [ ] 🔵 Diagrama de arquitectura (C4 o Mermaid) — componentes y cómo se hablan.
- [ ] 🔵 ADRs — decisiones técnicas y su porqué, en notas cortas.
- [ ] 🔵 RUNBOOK.md — qué hacer si el servicio falla.
- [ ] 🔵 Badges — estado de CI, cobertura y licencia de un vistazo.
- [ ] 🔵 README con capturas o GIF — muestra el flujo funcionando (Swagger, Postman o CLI).
- [ ] 🟣 README en inglés o bilingüe — más alcance.

## 🔌 2. Diseño de la API

- [ ] 🟢 Rutas REST por recurso — plural, sin verbos, sin barra final, anidación de un nivel.
- [ ] 🟢 Status HTTP semántico — 201+Location al crear, 204 al borrar, 409/412/422/429 al fallar; nunca 200 con error.
- [ ] 🟢 DTOs separados de la entidad — no exponer el modelo ni bindear el request a la entidad (mass assignment).
- [ ] 🟢 Errores estándar (RFC 9457) — un solo formato JSON para todos.
- [ ] 🟢 Validación estricta de entrada — rechazar por defecto.
- [ ] 🟢 Paginación, filtros y ordenamiento — mismos nombres en cada recurso.
- [ ] 🟢 Límite de body y timeouts — una petición lenta no agota recursos.
- [ ] 🟢 AuthN/AuthZ documentadas — JWT, OAuth2 o API key con scopes.
- [ ] 🟢 Ejemplos request/response — camino feliz y errores comunes.
- [ ] 🔵 OpenAPI generado desde el código — el spec no se desincroniza.
- [ ] 🔵 Colección Postman / Bruno / .http — con variables por entorno.
- [ ] 🔵 Envelope único — mismo sobre {data, meta} en éxito y {error} en fallo, en todos los endpoints.
- [ ] 🔵 Convenciones de campos — snake_case, fechas ISO 8601 UTC y dinero en unidad mínima, nunca float.
- [ ] 🔵 Versionado (/v1/...) y política de deprecación — la versión mayor en la ruta y un plan para apagarla.
- [ ] 🔵 Idempotency keys en POST — reintentar sin duplicar el efecto.
- [ ] 🔵 Concurrencia optimista — ETag + If-Match; conflicto → 412 o 409.
- [ ] 🔵 Rate limiting y CORS — limitar abuso y orígenes permitidos.
- [ ] 🟣 Paginación por cursor — cursor opaco, per_page con máximo duro y orden estable por defecto.
- [ ] 🟣 Linter de OpenAPI (Spectral) — buenas prácticas, no solo JSON válido.
- [ ] 🟣 Breaking changes en PR (oasdiff) — avisa antes de romper.
- [ ] 🟣 Webhooks con firma — entregas firmadas, reintentos con backoff y consumidor idempotente.

## 🧪 3. Testing

- [ ] 🟢 Pruebas unitarias — lógica aislada y rápidas.
- [ ] 🟢 Integración con Testcontainers — dependencias reales en Docker.
- [ ] 🟢 Pruebas de humo post-deploy — ¿arranca y responde?
- [ ] 🟢 Datos deterministas y tests aislados — cada uno crea sus datos, sin fallos aleatorios.
- [ ] 🔵 Pruebas de contrato — el spec y la implementación coinciden.
- [ ] 🔵 Pruebas E2E — un flujo completo como el usuario.
- [ ] 🔵 Concurrencia (race detector) — si hay hilos o workers.
- [ ] 🔵 Autorización (BOLA/IDOR) — A no lee los datos de B.
- [ ] 🔵 Cobertura (Codecov) — tendencia, no meta absoluta.
- [ ] 🔵 Probar idempotencia — mismo Idempotency-Key devuelve la misma respuesta, sin duplicados.
- [ ] 🟣 Carga y estrés (k6) — límites y punto de degradación.
- [ ] 🟣 Fuzzing — entradas aleatorias para encontrar crashes.
- [ ] 🟣 Mutación — ¿los tests detectan los errores?
- [ ] 🟣 DAST con OWASP ZAP — la app en ejecución, desde fuera.

## ⚙️ 4. CI/CD

- [ ] 🟢 CI: lint + test + build — cada push se valida solo.
- [ ] 🟢 Branch protection — PR con CI en verde y revisión.
- [ ] 🟢 Pre-commit hooks — lint, formato y gitleaks antes de commitear.
- [ ] 🔵 Publicar imagen (GHCR/ECR) — se despliega lo que se probó.
- [ ] 🔵 Deploy a staging — validar antes de producción.
- [ ] 🔵 OIDC del CI al cloud — credenciales temporales, sin claves fijas.
- [ ] 🔵 Aprobación manual en prod — staging va solo; prod espera.
- [ ] 🔵 Rollback documentado — volver atrás, y probarlo alguna vez.
- [ ] 🔵 Conventional Commits + releases — versión y changelog automáticos.
- [ ] 🟣 Caché de dependencias y capas — CI más rápido.
- [ ] 🟣 SBOM y firma de imagen — qué lleva y quién la construyó.

## 🔐 5. Seguridad (DevSecOps)

- [ ] 🟢 Dependabot alerts revisadas — sin PRs automáticos; correcciones manuales en una rama normal.
- [ ] 🟢 gitleaks — secretos fuera del código y del historial.
- [ ] 🟢 .env.example + Secrets — variables documentadas, valores nunca.
- [ ] 🔵 Trivy — CVEs en la imagen y en las dependencias.
- [ ] 🔵 SAST — CodeQL, Semgrep o gosec sobre el código.
- [ ] 🔵 Mínimo privilegio — solo lo necesario, nada de admin.
- [ ] 🔵 Headers de seguridad — HSTS, CSP y nosniff.
- [ ] 🔵 Access token corto + refresh rotativo — revocable al reuso.
- [ ] 🔵 RBAC/ABAC — permisos en cada endpoint, no en el frontend.
- [ ] 🔵 OWASP API Top 10 — checklist antes de cerrar el proyecto.
- [ ] 🔵 SECURITY.md — cómo reportar una vulnerabilidad y con qué SLA de respuesta.
- [ ] 🟣 Escaneo de IaC (tfsec/Checkov) — Terraform inseguro.

## 📊 6. Observabilidad

- [ ] 🟢 Logs sin PII — ni emails, ni IPs, ni tokens.
- [ ] 🟢 /health y /ready — vive / puede recibir tráfico.
- [ ] 🟢 Graceful shutdown — terminar lo en curso antes de salir.
- [ ] 🟢 request-id/trace-id — reconstruir una petición completa.
- [ ] 🔵 OpenTelemetry — métricas, logs y trazas con un SDK.
- [ ] 🔵 Prometheus — RED por endpoint, USE en recursos.
- [ ] 🔵 Loki — logs JSON con campos consultables.
- [ ] 🔵 Grafana versionado — dashboards como código, en el repo.
- [ ] 🔵 Alertas básicas — error rate, latencia y caídas.
- [ ] 🔵 Error tracking — Sentry agrupa excepciones con contexto.
- [ ] 🟣 Tempo — trazas de una petición entre servicios.
- [ ] 🟣 SLIs/SLOs — objetivo numérico y error budget.

## 🐳 7. Contenedores y entorno local

- [ ] 🟢 Multi-stage — compila en una etapa y ejecuta en otra.
- [ ] 🟢 No root + imagen mínima — distroless o alpine.
- [ ] 🟢 .dockerignore — no copiar node_modules, .git ni secretos.
- [ ] 🟢 docker-compose — todo el stack local con un comando.
- [ ] 🔵 Solo lectura, sin escalada — menos superficie de ataque.
- [ ] 🔵 HEALTHCHECK — el contenedor informa si está sano.
- [ ] 🟣 Imágenes por digest — build reproducible.

## ☁️ 8. Cloud (AWS u otro proveedor)

- [ ] 🔵 Terraform (o OpenTofu) — infraestructura versionada, con destroy para apagar lo que no uses.
- [ ] 🔵 Contenedor gestionado + BD — ECS Fargate, Cloud Run…
- [ ] 🔵 Secretos en gestor dedicado — Secrets Manager o Vault.
- [ ] 🔵 Presupuesto con alerta — AWS Budgets avisa antes.
- [ ] 🔵 Estado remoto — tfstate en S3 + lock, o Terraform Cloud.
- [ ] 🔵 Un stack por entorno — dev, staging y prod separados.
- [ ] 🟣 LocalStack — emulador local de AWS, sin gastar.

## ☸️ 9. Kubernetes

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
- [ ] 🟢 Seeds — datos de ejemplo reproducibles.
- [ ] 🟢 Config por entorno — 12-factor, dev/staging/prod con los mismos procesos.
- [ ] 🟢 Makefile o Taskfile — make test, make run, make deploy.
- [ ] 🔵 Pooling de conexiones — reutilizar, no abrir una por petición.
- [ ] 🔵 Prevención de N+1 — Preload/JOIN y verificar queries por request en los listados.
- [ ] 🔵 Backup y restore probado — restaurar también se prueba.
- [ ] 🔵 Datos anonimizados — fuera de producción, nunca datos reales.
- [ ] 🟣 Índices revisados — EXPLAIN ANALYZE a las consultas lentas.

## 🧰 11. Higiene del repositorio

- [ ] 🟢 .gitignore — sin binarios, dependencias ni .env.
- [ ] 🟢 LICENSE — sin licencia, nadie puede usarlo legalmente.
- [ ] 🟢 Historial limpio — sin secretos ni datos personales.
- [ ] 🔵 .editorconfig — mismo indentado y fin de línea.
- [ ] 🔵 Plantillas de issue y PR — qué información hace falta.
- [ ] 🔵 Releases + CHANGELOG con SemVer — versión y notas generadas de los commits.
- [ ] 🟣 CODEOWNERS — quién revisa cada carpeta.
- [ ] 🟣 .gitattributes — saltos de línea iguales en todo SO.

## 💼 12. Portafolio

- [ ] 🔵 Demo con URL pública — que cualquiera pueda probarlo.
- [ ] 🟣 Un post por proyecto — decisiones y problemas, en corto.

## 🎯 Proyectos insignia

- [ ] Proyecto 1
- [ ] Proyecto 2
- [ ] Proyecto 3

## 🗓️ Seguimiento

| Repo | Docs | API | Tests | CI | Docker | Observ. | Seg. | Datos | Cloud | K8s |
|---|---|---|---|---|---|---|---|---|---|---|
| Proyecto 1 | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |
| Proyecto 2 | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |
| Proyecto 3 | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |
