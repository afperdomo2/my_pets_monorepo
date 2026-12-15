# 🗺️ Arquitectura del frontend — componentes y rutas

SPA Vue 3 + Vite + TypeScript. La vista no habla directo con la API: pasa por composables de
TanStack Query, servicios HTTP y el cliente `http.ts`. El detalle de la decisión está en
[ADR-0003](../adr/0003-frontend-vue-pinia-tanstack-vue-router.md) y las convenciones en
[`conventions.md`](conventions.md).

## 🧩 Componentes y capas

```mermaid
flowchart TD
  subgraph Entrada
    MAIN["main.ts<br/>Pinia + Router + Vue Query<br/>authStore.initSession() antes de mount"]
    APP["App.vue<br/>RouterView + useInstallPrompt"]
  end

  MAIN --> APP

  subgraph Routing["Router y guards"]
    ROUTER["router/index.ts<br/>history mode + lazy routes"]
    GUARD["beforeEach<br/>sesión, setup, requiresSystemUser"]
  end

  APP --> ROUTER
  ROUTER --> GUARD
  GUARD --> AUTH["stores/auth.ts<br/>Pinia: usuario y sesión"]
  GUARD --> SETUP["services/setupService.ts<br/>estado de inicialización"]

  subgraph Layouts["Layouts y vistas"]
    PUBLIC["Vistas públicas<br/>LoginView · RegisterView · SetupView"]
    LAYOUT["AppLayout.vue<br/>AppSidebar + main"]
    VIEWS["Vistas autenticadas<br/>Home · Pets · PetDetail · Vaccines<br/>Reports · Profile · Users · HealthCatalog"]
    REPORT["PetReportView<br/>vista imprimible sin layout"]
  end

  ROUTER --> PUBLIC
  ROUTER --> LAYOUT
  LAYOUT --> VIEWS
  ROUTER --> REPORT

  subgraph Data["Acceso a datos"]
    COMP["composables/<br/>usePets · useVaccines · useReports ...<br/>TanStack Query: query/mutation"]
    SVC["services/<br/>petService · vaccineService · authService ..."]
    HTTP["services/http.ts<br/>fetch('/api/v1') + credentials: include"]
  end

  VIEWS --> COMP
  PUBLIC --> AUTH
  COMP --> SVC
  SVC --> HTTP
  HTTP --> API[("API Go<br/>/api/v1")]
  API -->|"cookies HttpOnly"| HTTP

  subgraph Forms["Formularios y UI"]
    SCHEMAS["schemas/ Zod + vee-validate"]
    MODALS["components/<br/>modales, tablas, cards, ui"]
  end

  VIEWS --> MODALS
  MODALS --> SCHEMAS
  MODALS --> COMP
  SCHEMAS -.->|"validación cliente"| SVC
```

- **Estado de sesión/UI**: Pinia (`stores/auth.ts`, `stores/ui.ts`). Es lo único global del
  cliente.
- **Estado del servidor**: TanStack Query en `composables/`, con caché, invalidación y estados de
  carga/error.
- **Acceso HTTP**: `services/http.ts` centraliza base URL, cabeceras y `credentials: 'include'`.
  Excepciones: `healthCatalogService` y `setupService` tienen su propio `request()`.
- **Formularios**: schemas Zod en `schemas/` + vee-validate en los modales.
- **Tipos**: `types/` refleja las structs Go.

## 🧭 Mapa de rutas

```mermaid
flowchart LR
  START(["Navegación"]) --> PUBLIC_CHK{"¿Setup requerido?"}
  PUBLIC_CHK -->|"sí"| SETUP["/setup<br/>SetupView (público)"]
  PUBLIC_CHK -->|"no"| AUTH_CHK{"¿requiresAuth<br/>y sin sesión?"}
  AUTH_CHK -->|"sí"| LOGIN["/login · /register"]
  AUTH_CHK -->|"no"| ROUTE{"Ruta solicitada"}

  ROUTE --> HOME["/<br/>HomeView"]
  ROUTE --> PETS["/pets<br/>PetsView"]
  ROUTE --> PET["/pets/:id<br/>PetDetailView"]
  PET --> VAC["/pets/:id/vaccines"]
  PET --> DEW["/pets/:id/deworming"]
  PET --> EXM["/pets/:id/exams"]
  ROUTE --> VACCINES["/vaccines<br/>VaccinesView"]
  ROUTE --> REPORTS["/reports<br/>ReportsView"]
  ROUTE --> REPORT_PET["/reports/pets/:petId<br/>PetReportView (sin layout)"]
  ROUTE --> PROFILE["/profile<br/>ProfileView"]
  ROUTE --> USERS["/users<br/>UsersView<br/>requiresSystemUser"]
  ROUTE --> HC["/health-catalog/:category<br/>HealthCatalogLayout → HealthCatalogView<br/>requiresSystemUser"]
  ROUTE --> FALLBACK["/settings → / · catch-all → /login"]

  SETUP --> LOGIN
```

| Ruta | Nombre | Vista | Acceso | Notas |
|---|---|---|---|---|
| `/login`, `/register` | `login`, `register` | `LoginView`, `RegisterView` | Público | Redirige a `/` si hay sesión |
| `/setup` | `setup` | `SetupView` | Público | Solo cuando no hay usuarios |
| `/` | `home` | `HomeView` | JWT | Layout con sidebar |
| `/pets` | `pets` | `PetsView` | JWT | Listado paginado |
| `/pets/:id` | `pet-detail` | `PetDetailView` | JWT | Redirige a `vaccines`; hijos anidados |
| `/pets/:id/vaccines` | `pet-detail-vaccines` | `PetVaccinesView` | JWT | Hijo de `PetDetailView` |
| `/pets/:id/deworming` | `pet-detail-deworming` | `PetDewormingView` | JWT | Hijo de `PetDetailView` |
| `/pets/:id/exams` | `pet-detail-exams` | `PetExamsView` | JWT | Hijo de `PetDetailView` |
| `/vaccines` | `vaccines` | `VaccinesView` | JWT | Próximas aplicaciones e historial |
| `/reports` | `reports` | `ReportsView` | JWT | Cobertura preventiva |
| `/reports/pets/:petId` | `report-pet` | `PetReportView` | JWT | Sin `AppLayout`, imprimible |
| `/profile` | `profile` | `ProfileView` | JWT | Datos y cambio de contraseña |
| `/users` | `users` | `UsersView` | JWT + admin | `requiresSystemUser` |
| `/health-catalog/:category` | `health-catalog-category` | `HealthCatalogView` | JWT + admin | Envuelto por `HealthCatalogLayout` |
| `/settings` | — | — | — | Redirige a `/` |
| `/:pathMatch(.*)*` | — | — | — | Redirige a `/login` |

## 🔄 Flujo de datos típico

1. La vista dispara una acción del usuario o se monta.
2. Un composable de `composables/` ejecuta `useQuery`/`useMutation` de TanStack Query.
3. El composable llama a un servicio de `services/`.
4. El servicio usa `get/post/put/patch/del` de `services/http.ts`.
5. `http.ts` hace `fetch('/api/v1/...')` con `credentials: 'include'`; en dev Vite hace proxy a
   `:8080` y en producción nginx/ALB enruta a la API.
6. La API responde JSON; los tipos de `types/` mantienen el contrato con las structs Go.
7. Una mutación invalida las queries relacionadas y la UI se actualiza.
