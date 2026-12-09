# Arquitectura de DBP

DBP es un editor visual y un servidor MCP para diseñar bases de datos. Se distribuye como **un solo binario Go** que sirve la API REST, el endpoint MCP, los WebSockets de colaboración y el frontend React ya compilado.

```
┌──────────────────────── Navegador ────────────────────────┐      ┌──── Agente IA ────┐
│ React 19 + React Flow + ELK  (SPA, react-router)          │      │  cliente MCP      │
└───────┬──────────────────────────┬────────────────────────┘      └────────┬──────────┘
        │ REST /api/*              │ WebSocket /ws/projects/{id}             │ /mcp
┌───────▼──────────────────────────▼────────────────────────────────────────▼──────────┐
│ platform: rest · events (Hub) · mcpserver · web · health · config                    │
├──────────────────────────────────────────────────────────────────────────────────────┤
│ features: auth  |  projects (commands · queries · operations · rules · sqlgen · ...) │
├──────────────────────────────────────────────────────────────────────────────────────┤
│ kernel: errores, Actor, motores SQL (postgresql · sqlite · sqlserver)                │
├──────────────────────────────────────────────────────────────────────────────────────┤
│ store (sqlc + pgx) ──► PostgreSQL (migraciones goose)                                │
└──────────────────────────────────────────────────────────────────────────────────────┘
```

---

## 1. Backend (Go, `backend/`)

### 1.1 Estructura de capas

| Carpeta | Papel |
| --- | --- |
| `cmd/dbp-server` | Punto de entrada: carga la configuración y llama a `app.Run`. |
| `internal/app` | *Composition root*: conecta pool, migraciones, features, hub de eventos y rutas. Aquí viven también las pruebas de integración de extremo a extremo. |
| `internal/platform` | Infraestructura transversal: HTTP (`rest`), WebSocket y presencia (`events`), servidor MCP (`mcpserver`), archivos estáticos (`web`), `health`, `postgres` y `config`. |
| `internal/kernel` | Núcleo compartido sin dependencias de features: errores tipados (`errors.go`), `Actor` y la abstracción de motores SQL (`engine`). |
| `internal/features/<feature>` | Funcionalidades de negocio (`auth`, `projects`). Cada una expone un `Feature` con `Register(*http.ServeMux)` y, si aplica, `RegisterMCP(*mcp.Server)`. |
| `api/features/*` | Contratos OpenAPI por feature (`*.openapi.yaml`); `internal/app/openapi_test.go` los valida contra las rutas. |

### 1.2 Patrones

**Vertical Slice Architecture.** Cada caso de uso es un paquete propio con su lógica y sus adaptadores de entrada:

```
features/auth/commands/login/
  handler.go   → Handle(ctx, repo, email, password)   (lógica)
  rest.go      → REST(repo, ...) http.HandlerFunc     (adaptador HTTP)
features/projects/commands/createtable/
  mcp.go       → herramienta MCP
```

Agregar un caso de uso significa crear una carpeta, no modificar una capa horizontal.

**CQRS ligero.** Las escrituras van en `commands/` (`createproject`, `applyoperations`, `setlock`, `triggerop`…) y las lecturas en `queries/` (`getmodel`, `getsql`, `getproblems`, `listprojects`…). Comparten el repositorio, pero no los modelos de entrada.

**Repository + Interface Segregation.** `domain.Repository` define el contrato mínimo y hay capacidades opcionales separadas (`LockWriter`, `LayoutWriter`, `MemberRepository`, `CommentStore`, `Importer`, `operations.Store`…). `projects.Feature.Register` solo registra una ruta si el repositorio cumple la interfaz correspondiente (`if w, ok := f.repo.(domain.LockWriter); ok {…}`). Así las pruebas pueden usar dobles con únicamente lo que necesitan.

**Command pattern + Registry/Factory (`operations/`).** Toda mutación del modelo es una operación con nombre (`create_table`, `update_column`, `create_index`…). `operation.go` mantiene un `registry map[string]func() Op` que construye la operación a partir de JSON, y cada `Op` implementa `Apply(*Context, *domain.Model) (Result, error)`. Los lotes admiten referencias `$n` al ID que produjo una operación anterior del mismo lote.

**Unit of Work transaccional (`store.Mutate`).** En una sola transacción:

1. bloquea el proyecto (`LockProject`, con control de rol);
2. carga el modelo completo y lo clona (`before`);
3. ejecuta la función de mutación sobre el modelo en memoria;
4. calcula `domain.Diff(before, after)` y persiste solo el diff;
5. incrementa `version` y escribe la entrada en el historial de cambios (`InsertChange`).

El resultado es una operación de todo o nada que no deja estados a medias.

**Concurrencia optimista.** Cada cambio incrementa `version`. Sin `merge`, si `expected_version` no coincide se responde 409 `conflict` con `current_version`. La web usa `merge: true`: el lote se aplica sobre la versión actual y gana la última escritura de cada campo.

**Validación como Specification/Policy (`rules/`).** `operations.Service` recibe un `Validator` (`rules.New()`) que revisa el modelo después de cada operación, solo en las referencias afectadas (`Touched`). Hay reglas por motor (`rules/sqlserverrules`) y un detector de problemas no bloqueantes (`problems.go`).

**Strategy por motor de base de datos.**
- `kernel/engine.Engine` es la interfaz de cada motor: tipos, `Capabilities` (índices parciales/por expresión, collation, autoincremento, acciones de FK, triggers, comillas…) y compatibilidad de tipos.
- `kernel/engine/registry` es el registro de los motores disponibles: `postgresql`, `sqlite` y `sqlserver`.
- `sqlgen` define una interfaz `dialect` (`createTable`, `alterFK`, `indexes`, `view`, `trigger`…) con una implementación por motor (`postgres.go`, `sqlite.go`, `sqlserver.go`).
- PostgreSQL y SQL Server tienen además un importador de SQL (`importsql.go`) apoyado en un escáner léxico propio (`sqlscan`).

El frontend consulta las capacidades en `GET /api/engines` y adapta la interfaz, de modo que las reglas de cada motor solo se definen en el backend.

**Observer / Pub-Sub para tiempo real.** `domain.Notifier` (`Changed`, `Layout`, `Comment`) lo implementa `platform/events.Hub`, que mantiene suscriptores por proyecto con canales con buffer. El handler WebSocket difunde eventos `changed`, `layout` y de comentarios, además de la presencia (`presence`, `presence_snapshot`, `presence_left`), con límites de tamaño y de frecuencia.

**Errores de dominio tipados.** `kernel.Error{Kind, Message, Details, CurrentVersion}` con constructores (`Invalid`, `NotFound`, `ConflictAt`, `Forbidden`, `Unauthorized`). `rest.WriteError` los traduce a códigos HTTP y a un JSON uniforme, y `mcpserver` los traduce a resultados de error MCP. La lógica nunca conoce el transporte.

**Un núcleo, varios adaptadores (estilo puertos y adaptadores).** El mismo `operations.Service` atiende REST (`modelop.REST`, `applyoperations.REST`) y MCP (`createtable/mcp.go`…). `kernel.Actor.Origin` (`web` | `mcp`) registra quién hizo el cambio.

**Middleware / Decorator HTTP.** `rest.Logging` (log estructurado JSON con `slog`) y `rest.Authenticate(auth, publicRoute)` envuelven los `ServeMux`. El servidor MCP usa `AddReceivingMiddleware` para normalizar los errores.

**Configuración por capas (Options).** `platform/config/options/*_settings.go` define una estructura por sección, y `config/source/viper.go` carga `config.<ENV>.yaml` con sobrescritura por variables de entorno.

**Apagado ordenado.** `signal.NotifyContext` con `SIGINT`/`SIGTERM` y `rest.Serve(ctx, …)`.

### 1.3 Persistencia

- **PostgreSQL** guarda los metadatos de la aplicación: usuarios, proyectos, tablas, columnas, índices, cambios, comentarios, etc.
- **sqlc** genera código Go tipado a partir de SQL (`store/queries/*.sql` → `store/sqlcgen`), con la configuración en `sqlc.yaml`. No hay ORM.
- **goose** aplica al arrancar las migraciones embebidas en `platform/postgres/migrations` (`00001…00017`).
- Los IDs son UUID estables (`google/uuid`), y la API y MCP los prefieren a los nombres.

### 1.4 Seguridad

- Contraseñas con **Argon2id** (`golang.org/x/crypto/argon2`).
- Sesiones con token aleatorio guardado como hash, en cookie (`auth.cookie_secure`).
- Tokens personales para MCP, roles por proyecto (`domain.CanEdit`), invitaciones y un dueño de instancia que se crea al arrancar (`SeedOwner`).

### 1.5 Bibliotecas del backend

| Biblioteca | Uso |
| --- | --- |
| `net/http` (stdlib, `ServeMux` con patrones `GET /api/…/{id}`) | Router y servidor HTTP; no se usa un framework web. |
| `log/slog` (stdlib) | Log estructurado en JSON. |
| `github.com/jackc/pgx/v5` | Driver y pool de PostgreSQL. |
| `github.com/sqlc-dev/sqlc` (tool) | Generación de código de acceso a datos. |
| `github.com/pressly/goose/v3` | Migraciones de esquema. |
| `github.com/modelcontextprotocol/go-sdk` | Servidor MCP (`/mcp`) y autenticación de herramientas. |
| `github.com/coder/websocket` | WebSockets de colaboración y presencia. |
| `github.com/spf13/viper` | Carga de configuración YAML y variables de entorno. |
| `github.com/google/uuid` | Identificadores. |
| `golang.org/x/crypto` | Argon2id para contraseñas. |
| `modernc.org/sqlite` (solo pruebas) | Ejecuta el DDL generado en SQLite real para validarlo. |
| `github.com/microsoft/go-mssqldb` (solo pruebas) | Valida el DDL contra SQL Server cuando hay cadena de conexión. |
| `gopkg.in/yaml.v3` (solo pruebas) | Lee los contratos OpenAPI en `openapi_test.go`. |

---

## 2. Frontend (React + TypeScript, `frontend/`)

### 2.1 Estructura

| Carpeta | Papel |
| --- | --- |
| `src/api` | Cliente HTTP por recurso (`projects.ts`, `model.ts`, `comments.ts`…) sobre `http.ts`. |
| `src/domain` | Tipos TypeScript del dominio (`Model`, `Operation`, `Project`, `PresenceState`…), espejo de la API. |
| `src/routes` | Definición de rutas (`createBrowserRouter`). |
| `src/shell` | Layout (`AppShell`), `AuthContext` y guardia `RequireAuth`. |
| `src/views` | Pantallas de nivel página: login, proyectos, perfil, tokens, usuarios. |
| `src/editor` | El editor, organizado por funcionalidad: `canvas`, `inspector`, `store`, `history`, `navigation`, `sql`, `problems`, `presence`, `comments`, `useCases`, `views`, `members`, `changes`. |
| `src/realtime` | Conexión WebSocket por proyecto (`eventsConnection`, `EventsProvider`, `clientId`). |
| `src/hooks`, `src/components`, `src/theme`, `src/styles` | Utilidades, componentes compartidos, tema claro/oscuro y tokens SCSS. |

### 2.2 Patrones

**Organización por funcionalidad (feature folders).** Cada subcarpeta de `editor/` agrupa sus componentes, la lógica pura, los estilos (`*.module.scss`) y las pruebas (`*.test.ts[x]`) junto al código.

**Estado con Reducer + Context (estilo Flux sin librería).** `editor/store/editorReducer.ts` es un reducer puro con acciones discriminadas (`model`, `layout`, `lock`, `select`, `history`, `status`…). `EditorContext.tsx` lo expone mediante `useEditor()` junto con las acciones asíncronas (`apply`, `undo`, `redo`, `saveLayout`, `setLock`…). No hay Redux ni Zustand.

**Command pattern en el cliente.** El editor no modifica el modelo directamente: envía `Operation[]` a `POST /api/projects/{id}/operations`, el mismo lenguaje de operaciones que el backend y MCP.

**Deshacer/rehacer por diff inverso.** `editor/history/diff.ts` calcula las operaciones que llevan de un modelo a otro, y `remap.ts` reasigna los IDs cuando deshacer recrea entidades con IDs nuevos. Los atajos de teclado están en `useUndoShortcuts.ts`.

**Provider + Observer para tiempo real.** `EventsProvider` abre una conexión por proyecto con un `client_id` UUID por pestaña. Los componentes se suscriben a los eventos `changed`, `layout` y `presence` y descartan sus propios ecos comparando `client_id`.

**Lógica pura separada de la vista.** Los cálculos geométricos y de grafo (`graph.ts`, `overlap.ts`, `tableCollision.ts`, `routeRelation.ts`, `autoLayout.ts`) son funciones sin React y se prueban por separado.

**Cliente HTTP con errores tipados.** `api/http.ts` centraliza `fetch` con cookies, un timeout de 15 s, cancelación con `AbortSignal` y la clase `ApiError` (`code`, `status`, `details`, `current_version`), que refleja el formato de error del backend.

**Guardia de rutas.** `RequireAuth` protege las rutas privadas, y las rutas heredadas (`/vistas/:id`) redirigen a `/casos-de-uso/:id` desde un `loader`.

**CSS Modules + design tokens.** Un `*.module.scss` por componente, con `styles/_tokens.scss`, `_theme.scss` y `_breakpoints.scss` como base común.

**React Compiler.** Memoización automática con `babel-plugin-react-compiler`, en lugar de `useMemo`/`useCallback` manuales.

### 2.3 Bibliotecas del frontend

| Biblioteca | Uso |
| --- | --- |
| `react` / `react-dom` 19 | UI. |
| `react-router` 7 | Enrutado de la SPA. |
| `@xyflow/react` (React Flow) | Lienzo del diagrama: nodos de tabla, vista y comentario, y aristas de relación. |
| `elkjs` | Algoritmo de organización automática del diagrama («Organizar»). |
| `react-markdown` | Notas de casos de uso y comentarios en Markdown. |
| `vite` 8 + `@vitejs/plugin-react` + `@rolldown/plugin-babel` | Bundler y servidor de desarrollo, con proxy de `/api`, `/mcp` y `/ws` al backend. |
| `babel-plugin-react-compiler` | React Compiler. |
| `typescript` 7 | Tipado estático. |
| `sass` | SCSS y CSS Modules. |
| `oxlint` | Linter. |
| `vitest` + `jsdom` + `@testing-library/react` / `user-event` | Pruebas unitarias y de componentes. |
| `@playwright/test` | Pruebas E2E en `e2e/` (las mantiene QA). |

---

## 3. Flujo de una edición

1. El usuario cambia una columna en el inspector y `useEditor().apply([{op:'update_column', …}])` envía el lote con `merge: true` y su `client_id`.
2. `applyoperations.REST` decodifica la petición y llama a `operations.Service.Apply`.
3. `store.Mutate` abre la transacción, bloquea el proyecto y carga el modelo. Cada `Op.Apply` se ejecuta y `rules` valida el resultado.
4. Se persiste el diff, se incrementa `version` y se guarda el cambio en el historial.
5. `Notifier.Changed` hace que el `Hub` difunda `changed` a todas las pestañas del proyecto por WebSocket.
6. Las demás pestañas recargan el modelo, y la de origen ignora el eco por su `client_id`.

Un agente MCP sigue los mismos pasos 2–5 con `Origin = mcp`, por lo que sus cambios aparecen en vivo en el editor.

---

## 4. Construcción y despliegue

- **Dockerfile multi-stage:** Node 24 compila el frontend, Go 1.27 compila un binario estático (`CGO_ENABLED=0`, multiarquitectura con `TARGETOS`/`TARGETARCH`) y la imagen final es Alpine con un usuario sin privilegios y `HEALTHCHECK` sobre `/readyz`.
- El backend sirve el `dist/` del frontend (`platform/web`), así que un solo contenedor contiene toda la aplicación.
- `docker-compose.yml` (local) y `docker-compose.prod.yml` levantan la aplicación y PostgreSQL. Los detalles están en `docs/despliegue.md`.

---

## 5. Estrategia de pruebas

- **Backend:** pruebas unitarias en cada paquete, integración en `internal/app` con PostgreSQL real, pruebas *golden* de SQL en `sqlgen/testdata`, ejecución del DDL generado en SQLite y SQL Server, pruebas de cada migración y validación del contrato OpenAPI y MCP.
- **Frontend:** Vitest con Testing Library junto a cada componente o módulo, y Playwright para los flujos E2E.
