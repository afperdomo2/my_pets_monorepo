# ✅ Checklist — Frontend

> Fuente: [Frontend — Notion](https://app.notion.com/p/Frontend-42f63804272e81cbaed0daf4c6339686)
> Estados: `- [ ]` pendiente · `- [x]` hecho

## 📚 1. Documentación y onboarding

- [ ] 🟢 README con el "qué" en 2 líneas y cómo correrlo con un comando — qué problema resuelve y para quién.
- [ ] 🟢 Variables de entorno documentadas — .env.example con cada variable y su propósito.
- [ ] 🔵 Diagrama de arquitectura de componentes y rutas — qué pinta qué y cómo se comunican.
- [ ] 🔵 ADRs de UI y estado — por qué ese framework, esa librería de estado y ese router.
- [ ] 🔵 Capturas o GIF del flujo principal — muestra el producto funcionando sin clonar.
- [ ] 🟣 Storybook o catálogo publicado — componentes y estados navegables.
- [ ] 🟣 Guía de contribución y convenciones — nombres, carpetas y estilo de commits.
- [ ] 🟣 README bilingüe — más alcance para portafolio.

## 🧱 2. Arquitectura y estructura

- [ ] 🟢 Estructura por features/dominios — no carpetas gigantes de "components" y "utils".
- [ ] 🟢 Separación UI / lógica / acceso a datos — la vista no sabe cómo se obtiene la información.
- [ ] 🔵 Estado explícito y sin duplicar — local para lo local, global solo para lo global.
- [ ] 🔵 Tipado estricto — TypeScript en modo strict y sin any en el contrato de props.
- [ ] 🔵 Rutas declarativas con lazy loading — cada ruta carga solo lo que necesita.
- [ ] 🔵 Manejo de errores de render — error boundaries por sección, no una pantalla en blanco.
- [ ] 🟣 Feature flags — desacoplar despliegue de release.
- [ ] 🟣 Design tokens compartidos — la misma fuente de verdad que el design system.
- [ ] 🟣 SSR o SSG justificado — SEO o primera carga real, no por moda.

## 🎨 3. UI y sistema de componentes

- [ ] 🟢 Componentes reutilizables — sin estilos sueltos ni copiar y pegar bloques.
- [ ] 🟢 Estados de carga, vacío y error en cada vista de datos — los tres, siempre.
- [ ] 🟢 Diseño responsive — breakpoints definidos y probados en móvil real.
- [ ] 🔵 Sistema de componentes con variantes — props tipadas en vez de booleanos acumulados.
- [ ] 🔵 Tokens de color, espaciado y tipografía — nada de valores mágicos en el CSS.
- [ ] 🔵 Temas (claro/oscuro) sin duplicar estilos — variables, no dos hojas paralelas.
- [ ] 🔵 Formularios con validación y feedback inmediato — mensajes junto al campo.
- [ ] 🟣 Storybook con estados y props documentadas — el componente se revisa antes de integrarse.
- [ ] 🟣 Animaciones respetando prefers-reduced-motion — movimiento opcional, nunca impuesto.

## ♿ 4. Accesibilidad (a11y)

- [ ] 🟢 HTML semántico — botones que son button, labels asociados y headings en orden.
- [ ] 🟢 Navegación completa por teclado — todo lo clickeable se alcanza con Tab y se activa con Enter.
- [ ] 🟢 Contraste suficiente — WCAG AA como mínimo en texto y controles.
- [ ] 🔵 Foco visible y gestionado — en modales y cambios de ruta el foco no se pierde.
- [ ] 🔵 Textos alternativos y ARIA solo cuando hace falta — el HTML semántico primero.
- [ ] 🔵 axe o Lighthouse a11y en CI — sin violaciones críticas antes de mergear.
- [ ] 🟣 Lectores de pantalla probados — NVDA o VoiceOver en el flujo principal.
- [ ] 🟣 Preferencias del usuario — zoom al 200% y reduced motion sin romper el layout.

## 🧪 5. Testing

- [ ] 🟢 Tests de componentes críticos — los que sostienen la navegación y los formularios.
- [ ] 🟢 Tests de lógica pura — utils, hooks y transformaciones sin renderizar.
- [ ] 🔵 Tests de integración de flujos — Testing Library sobre el comportamiento del usuario.
- [ ] 🔵 E2E de los 3 flujos principales — Playwright con datos controlados.
- [ ] 🔵 Mocks de red deterministas — MSW en vez de depender de una API real.
- [ ] 🔵 Cobertura como tendencia — no como meta absoluta.
- [ ] 🟣 Pruebas visuales de regresión — Chromatic o Percy sobre los componentes clave.
- [ ] 🟣 Prueba en navegadores reales — al menos Chrome, Safari y Firefox.
- [ ] 🟣 a11y automatizada en E2E — axe integrado en los flujos críticos.

## ⚡ 6. Rendimiento (Core Web Vitals)

- [ ] 🟢 Build de producción limpio — sin warnings críticos ni código muerto evidente.
- [ ] 🟢 Presupuesto de bundle definido — un límite en KB que el CI respeta.
- [ ] 🔵 LCP, CLS e INP medidos — con objetivo numérico, no "se siente rápido".
- [ ] 🔵 Code splitting y lazy loading — rutas y componentes pesados bajo demanda.
- [ ] 🔵 Imágenes optimizadas — formato moderno, tamaño correcto y lazy loading.
- [ ] 🔵 Lighthouse en CI con umbral — el rendimiento no se degrada sin avisar.
- [ ] 🟣 Análisis de bundle — treemap y limpieza de dependencias innecesarias.
- [ ] 🟣 Prefetch y preload medidos — solo lo que el usuario va a necesitar.

## 🔒 7. Seguridad del frontend

- [ ] 🟢 Sin secretos ni tokens en el bundle — todo lo que se envía al navegador es público.
- [ ] 🟢 Dependencias escaneadas — Dependabot alerts + `npm audit`; correcciones manuales en una rama normal.
- [ ] 🔵 CSP y headers de seguridad — XSS mitigado desde la respuesta, no desde el componente.
- [ ] 🔵 Sanitización de HTML y URLs — dangerouslySetInnerHTML solo con sanitizador.
- [ ] 🔵 Sesión en cookie httpOnly — no tokens de larga vida en localStorage.
- [ ] 🔵 Validación también en el servidor — el front valida por UX, no por seguridad.
- [ ] 🟣 SRI en scripts de terceros — integridad de lo que no controlas.
- [ ] 🟣 Consentimiento de cookies y analítica — sin tracking antes del opt-in.

## ⚙️ 8. Build, CI/CD y despliegue

- [ ] 🟢 Build reproducible — versión de runtime y gestor de paquetes fijadas.
- [ ] 🟢 CI: lint + typecheck + tests + build — cada push se valida solo.
- [ ] 🔵 Preview deploy por PR — revisar la UI antes de mergear.
- [ ] 🔵 Variables por entorno — sin secretos en el repo ni en el bundle.
- [ ] 🔵 Rollback y cache invalidation — volver atrás sin usuarios con assets viejos.
- [ ] 🔵 Release versionada con changelog — qué cambió y cuándo.
- [ ] 🟣 Canary o despliegue por porcentaje — validar con tráfico real.
- [ ] 🟣 Monitoreo de errores de build y deploy — el pipeline avisa, no el usuario.

## 🌍 9. i18n y contenido

- [ ] 🟢 Textos fuera del código — i18n o constantes, nada de strings hardcodeados.
- [ ] 🟢 Formato por locale — fechas, números y moneda según la región.
- [ ] 🔵 Traducciones con fallback — sin claves huérfanas ni pantallas vacías.
- [ ] 🔵 SEO por ruta — title, meta description, Open Graph y canonical.
- [ ] 🔵 Sitemap y robots — solo para sitios públicos.
- [ ] 🟣 RTL y pluralización compleja — si el producto lo requiere.

## 📈 10. Observabilidad del frontend

- [ ] 🟢 Errores capturados con contexto — Sentry o equivalente, con release y usuario anonimizado.
- [ ] 🟢 Logs sin PII — ni emails, ni tokens, ni datos personales en el cliente.
- [ ] 🔵 Web Vitals de usuarios reales — RUM, no solo laboratorio.
- [ ] 🔵 Analítica de eventos clave — con consentimiento y sin ruido.
- [ ] 🔵 Correlación error ↔ release — saber qué versión rompió qué.
- [ ] 🟣 Session replay con muestreo — útil, pero con privacidad por defecto.

## 💼 11. Portafolio

- [ ] 🟢 Demo con URL pública — que cualquiera pueda probarlo en 30 segundos.
- [ ] 🔵 Un post por proyecto — decisiones de UI, rendimiento y a11y.
- [ ] 🟣 Métricas documentadas — Lighthouse, tamaño de bundle y cobertura.

## 🗓️ Seguimiento

| Repo | Docs | UI | a11y | Tests | Perf | Seg. | CI | Obs. |
|---|---|---|---|---|---|---|---|---|
| Proyecto 1 | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |
| Proyecto 2 | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |
| Proyecto 3 | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |
