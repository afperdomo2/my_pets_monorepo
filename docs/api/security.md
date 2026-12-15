# Revisión OWASP API Security Top 10

Estado rápido del proyecto frente a OWASP API Top 10 (2023):

| Riesgo | Estado / mitigación |
|---|---|
| API1 BOLA | Ownership por `ownerID` en dominios; corregido `vaccine_application`; tests de aislamiento en repos. |
| API2 Broken Auth | Cookies HttpOnly/Secure, access 20 min, refresh rotativo con detección de reuso, logout y cambio de contraseña revocan sesiones. |
| API3 BOPLA | Payloads por dominio (`payload.go`) y binding con rechazo de campos desconocidos. |
| API4 Resource Consumption | Timeouts HTTP, límite de body 1 MiB, paginación con tope y rate limit por IP. |
| API5 BFLA | `is_system_user` verificado en servidor para usuarios y catálogo de salud; rutas admin protegidas en router. |
| API6 Business Flows | Límite de mascotas por usuario; validaciones de fechas/estados en handlers. |
| API7 SSRF | Sin consumo de URLs arbitrarias desde la API. |
| API8 Misconfiguration | CSP/nosniff/frame/referrer en API, CSP en nginx y headers en CloudFront; CORS restringido. |
| API9 Inventory | Swagger generado desde el código y `.http` versionado. |
| API10 Unsafe Consumption | Dependencias escaneadas (gitleaks, Trivy, CodeQL, govulncheck, npm audit); deuda de actualización pendiente. |

Pendientes conocidos: envelope único/RFC 9457, DTOs de respuesta completos, ETag/If-Match y
migraciones versionadas con rollback.
