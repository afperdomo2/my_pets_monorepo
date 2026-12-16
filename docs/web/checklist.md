# ✅ Checklist — Frontend

> Fuente: [Frontend — Notion](https://app.notion.com/p/Frontend-42f63804272e81cbaed0daf4c6339686)
> Estados: `- [ ]` pendiente · `- [x]` hecho

## 📚 1. Documentación y onboarding

- [x] 🟢 README con el "qué" en 2 líneas y cómo correrlo con un comando — qué problema resuelve y para quién.
- [x] 🟢 Variables de entorno documentadas — .env.example con cada variable y su propósito.
- [x] 🔵 Diagrama de arquitectura de componentes y rutas — qué pinta qué y cómo se comunican.
- [x] 🔵 ADRs de UI y estado — por qué ese framework, esa librería de estado y ese router.
- [x] 🔵 Capturas o GIF del flujo principal — muestra el producto funcionando sin clonar.
- [ ] 🟣 Storybook o catálogo publicado — componentes y estados navegables.
- [x] 🟣 Guía de contribución y convenciones — nombres, carpetas y estilo de commits.
- [x] 🟣 README bilingüe — más alcance para portafolio. _(README.en.md)_

## 🧱 2. Arquitectura y estructura

- [ ] 🟢 Estructura por features/dominios — no carpetas gigantes de "components" y "utils".
- [x] 🟢 Separación UI / lógica / acceso a datos — la vista no sabe cómo se obtiene la información.
- [x] 🔵 Estado explícito y sin duplicar — local para lo local, global solo para lo global.
- [x] 🔵 Tipado estricto — TypeScript en modo strict y sin any en el contrato de props.
- [x] 🔵 Rutas declarativas con lazy loading — cada ruta carga solo lo que necesita.
- [x] 🔵 Manejo de errores de render — error boundaries por sección, no una pantalla en blanco.
- [ ] 🟣 Feature flags — desacoplar despliegue de release.
- [ ] 🟣 Design tokens compartidos — la misma fuente de verdad que el design system.
- [x] 🟣 SSR o SSG justificado — SEO o primera carga real, no por moda. _(no se usa: SPA autenticada sin objetivo SEO, justificado en ADR-0003)_

## 🎨 3. UI y sistema de componentes

- [ ] 🟢 Componentes reutilizables — sin estilos sueltos ni copiar y pegar bloques.
- [x] 🟢 Estados de carga, vacío y error en cada vista de datos — los tres, siempre.
- [x] 🟢 Diseño responsive — breakpoints definidos y probados en móvil real.
- [x] 🔵 Sistema de componentes con variantes — props tipadas en vez de booleanos acumulados. _(components/ui con ActionButton, ActionMenu, StatusPill, DatePicker, paginación y progress; cobertura parcial)_
- [x] 🔵 Tokens de color, espaciado y tipografía — nada de valores mágicos en el CSS. _(tokens en base.css; quedan valores hardcodeados en varios componentes)_
- [ ] 🔵 Temas (claro/oscuro) sin duplicar estilos — variables, no dos hojas paralelas.
- [x] 🔵 Formularios con validación y feedback inmediato — mensajes junto al campo. _(Zod + vee-validate en formularios principales; citas y gastos con schemas Zod y errores por campo; resto con validación manual)_
- [ ] 🟣 Storybook con estados y props documentadas — el componente se revisa antes de integrarse.
- [x] 🟣 Animaciones respetando prefers-reduced-motion — movimiento opcional, nunca impuesto.

## ♿ 4. Accesibilidad (a11y)

- [ ] 🟢 HTML semántico — botones que son button, labels asociados y headings en orden. _(corregido orden de headings en auth y botón fuera del link; quedan labels sin asociar)_
- [ ] 🟢 Navegación completa por teclado — todo lo clickeable se alcanza con Tab y se activa con Enter.
- [ ] 🟢 Contraste suficiente — WCAG AA como mínimo en texto y controles.
- [x] 🔵 Foco visible y gestionado — en modales y cambios de ruta el foco no se pierde. _(directiva focus-trap en diálogos y foco al contenido tras navegar)_
- [ ] 🔵 Textos alternativos y ARIA solo cuando hace falta — el HTML semántico primero.
- [x] 🔵 axe o Lighthouse a11y en CI — sin violaciones críticas antes de mergear. _(axe en E2E y Lighthouse CI con assertion de accesibilidad)_
- [ ] 🟣 Lectores de pantalla probados — NVDA o VoiceOver en el flujo principal.
- [ ] 🟣 Preferencias del usuario — zoom al 200% y reduced motion sin romper el layout.

## 🧪 5. Testing

- [x] 🟢 Tests de componentes críticos — los que sostienen la navegación y los formularios. _(StatusPill con @vue/test-utils; base para el resto)_
- [x] 🟢 Tests de lógica pura — utils, hooks y transformaciones sin renderizar.
- [ ] 🔵 Tests de integración de flujos — Testing Library sobre el comportamiento del usuario.
- [ ] 🔵 E2E de los 3 flujos principales — Playwright con datos controlados.
- [x] 🔵 Mocks de red deterministas — MSW en vez de depender de una API real. _(MSW en http.test.ts)_
- [x] 🔵 Cobertura como tendencia — no como meta absoluta. _(Vitest coverage v8 y artefacto lcov en CI)_
- [ ] 🟣 Pruebas visuales de regresión — Chromatic o Percy sobre los componentes clave.
- [x] 🟣 Prueba en navegadores reales — al menos Chrome, Safari y Firefox. _(config Playwright con chromium, firefox y webkit)_
- [x] 🟣 a11y automatizada en E2E — axe integrado en los flujos críticos. _(smoke e2e con @axe-core/playwright)_

## ⚡ 6. Rendimiento (Core Web Vitals)

- [x] 🟢 Build de producción limpio — sin warnings críticos ni código muerto evidente.
- [x] 🟢 Presupuesto de bundle definido — un límite en KB que el CI respeta.
- [ ] 🔵 LCP, CLS e INP medidos — con objetivo numérico, no "se siente rápido".
- [x] 🔵 Code splitting y lazy loading — rutas y componentes pesados bajo demanda.
- [ ] 🔵 Imágenes optimizadas — formato moderno, tamaño correcto y lazy loading.
- [x] 🔵 Lighthouse en CI con umbral — el rendimiento no se degrada sin avisar. _(config .lighthouserc.json y job Lighthouse CI en frontend.yml)_
- [ ] 🟣 Análisis de bundle — treemap y limpieza de dependencias innecesarias.
- [ ] 🟣 Prefetch y preload medidos — solo lo que el usuario va a necesitar.

## 🔒 7. Seguridad del frontend

- [x] 🟢 Sin secretos ni tokens en el bundle — todo lo que se envía al navegador es público.
- [x] 🟢 Dependencias escaneadas — Dependabot alerts + `npm audit`; correcciones manuales en una rama normal.
- [x] 🔵 CSP y headers de seguridad — XSS mitigado desde la respuesta, no desde el componente.
- [x] 🔵 Sanitización de HTML y URLs — dangerouslySetInnerHTML solo con sanitizador.
- [x] 🔵 Sesión en cookie httpOnly — no tokens de larga vida en localStorage.
- [x] 🔵 Validación también en el servidor — el front valida por UX, no por seguridad.
- [x] 🟣 SRI en scripts de terceros — integridad de lo que no controlas. _(no se cargan scripts de terceros; solo estilos de Google Fonts)_
- [x] 🟣 Consentimiento de cookies y analítica — sin tracking antes del opt-in. _(sin analytics; solo cookie HttpOnly esencial de sesión)_

## ⚙️ 8. Build, CI/CD y despliegue

- [x] 🟢 Build reproducible — versión de runtime y gestor de paquetes fijadas.
- [x] 🟢 CI: lint + typecheck + tests + build — cada push se valida solo.
- [ ] 🔵 Preview deploy por PR — revisar la UI antes de mergear.
- [x] 🔵 Variables por entorno — sin secretos en el repo ni en el bundle.
- [x] 🔵 Rollback y cache invalidation — volver atrás sin usuarios con assets viejos. _(assets hasheados inmutables, index no-cache, CloudFront sin caché y rollback ECS documentado)_
- [x] 🔵 Release versionada con changelog — qué cambió y cuándo. _(GitHub Releases vía semantic-release; tags `vX.Y.Z`)_
- [ ] 🟣 Canary o despliegue por porcentaje — validar con tráfico real.
- [ ] 🟣 Monitoreo de errores de build y deploy — el pipeline avisa, no el usuario.

## 🌍 9. i18n y contenido

- [ ] 🟢 Textos fuera del código — i18n o constantes, nada de strings hardcodeados.
- [x] 🟢 Formato por locale — fechas, números y moneda según la región. _(Intl con locale es-ES)_
- [ ] 🔵 Traducciones con fallback — sin claves huérfanas ni pantallas vacías.
- [ ] 🔵 SEO por ruta — title, meta description, Open Graph y canonical.
- [x] 🔵 Sitemap y robots — solo para sitios públicos. _(no aplica: app privada detrás de login)_
- [x] 🟣 RTL y pluralización compleja — si el producto lo requiere. _(no requerido: producto solo en español)_

## 📈 10. Observabilidad del frontend

- [ ] 🟢 Errores capturados con contexto — Sentry o equivalente, con release y usuario anonimizado.
- [x] 🟢 Logs sin PII — ni emails, ni tokens, ni datos personales en el cliente.
- [ ] 🔵 Web Vitals de usuarios reales — RUM, no solo laboratorio.
- [ ] 🔵 Analítica de eventos clave — con consentimiento y sin ruido.
- [ ] 🔵 Correlación error ↔ release — saber qué versión rompió qué.
- [ ] 🟣 Session replay con muestreo — útil, pero con privacidad por defecto.
