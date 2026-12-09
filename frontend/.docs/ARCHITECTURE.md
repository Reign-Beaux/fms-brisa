# Agent Architecture — Frontend

## Project Structure

**Root:** `Frontend/`
**Entry Point:** `Frontend/src/main.tsx`
**Build Tool:** Vite 7.3.1
**Language:** TypeScript 5.9.3 (strict mode)

```
Frontend/src/
├── app/        ← Composition Root (Router, Providers, global Layout, Bootstrap, global styles)
├── core/       ← Technical Infrastructure (HTTP client, generic error handling, shared utilities)
├── domains/    ← Business Vertical Slices (one folder per capability)
├── widgets/    ← Smart reusable autonomous components
├── shared/     ← UI primitives, generic hooks, generic types
└── test/       ← MSW server handlers and test utilities
```

---

## Layer Responsibilities

### `app/` — Composition Root

Assembles the system. This is the only layer allowed to know about all domains simultaneously.

**Contains:**
- Root router configuration (`AppRouter.tsx`)
- Global providers (`QueryClientProvider`, `RouterProvider`, etc.)
- Root Layout component
- Application bootstrap logic
- Global CSS files (`styles/tokens.css`, `styles/reset.css`, `styles/global.css`)

**Rule:** No business logic. No domain-specific orchestration.

---

### `core/` — Technical Infrastructure

Business-agnostic utilities consumed by all other layers.

**Contains:**
- `http/` — Axios instance configured with `withCredentials: true` and interceptors (401 handling, error normalization)
- `errors/` — Generic error types (`ApiError`, `NetworkError`) and error parsing utilities

**Rule:** Must never import from `domains/`. It has zero knowledge of business concepts.

---

### `domains/` — Business Vertical Slices

Each subdirectory is an autonomous business capability. Domains do not import from each other.

**Internal structure per domain:**

```
domains/
└── transactions/
    ├── types/              ← TypeScript types. Must match backend DTOs exactly.
    │   └── transaction.types.ts
    ├── api/                ← Fetch functions using the Axios instance from core/
    │   └── transaction.api.ts
    ├── hooks/              ← TanStack Query hooks (useQuery, useMutation) + local UI state
    │   └── useTransactions.ts
    └── ui/                 ← Domain-exclusive components and pages
        ├── TransactionList.tsx
        ├── TransactionList.module.css
        └── TransactionForm.tsx
```

**`types/` — Domain Types**

- Defines all TypeScript interfaces and types for the domain.
- Field names must match the backend DTOs exactly.
- The `ui/` layer may use friendly display labels, but the underlying types always reflect the backend contract.

**`api/` — Backend Adapter**

- Contains plain async functions (not hooks) that call the backend via the Axios instance from `core/http/`.
- Returns typed responses mapped to domain types.
- No TanStack Query logic here — only the fetch function itself.

**`hooks/` — Data & State Layer**

- Wraps `api/` functions with TanStack Query (`useQuery`, `useMutation`).
- TanStack Query is the **source of truth for server state**.
- After mutations, uses `queryClient.invalidateQueries` to keep data fresh.
- Local transient UI state (`useState`, `useReducer`) lives here when it is scoped to a feature (e.g., pagination page, selected filter, modal open state).
- Zustand store for the domain when multiple components need to share client-side state that is not server data.

**`ui/` — Domain Components**

- Consumes hooks from `hooks/` only — never calls `api/` directly.
- Each component with styles has a co-located `.module.css` file.
- May use friendly UX terminology regardless of backend field names.
- Must include `Error Boundaries` at page level.

---

### `widgets/` — Smart Autonomous Components

Reusable pieces that encapsulate complex behavior not tied to any specific domain.

**Examples:** `DateRangePicker`, `CurrencyInput`, `PaginatedTable`, `ConfirmDialog`.

**Rule:** May depend on `core/` and `shared/`. Cannot depend on any `domains/` module.

---

### `shared/` — Primitives and Utilities

The lowest-level building blocks. Used everywhere.

**Contains:**
- `components/ui/` — Radix UI wrappers (Button, Input, Dialog, Select, etc.) with CSS Modules styling
- `hooks/` — Generic React hooks (`useDebounce`, `useMediaQuery`, etc.)
- `types/` — Generic TypeScript utility types
- `utils/` — Pure utility functions (`formatCurrency`, `formatDate`, etc.)

**Rule:** Zero business logic. Zero domain imports. Pure reusable primitives.

---

## Dependency Rules

```
app      →  domains | widgets | core | shared
domains  →  core | widgets | shared
widgets  →  core | shared
shared   →  (nothing internal)
core     →  (nothing internal)
```

**Absolute prohibitions:**
- `domains/X` → `domains/Y` — use TanStack Query cache invalidation or a shared Zustand store in `core/` instead.
- `shared` → `domains`
- `core` → `domains`

---

## Request / Interaction Flow

```
User Interaction
  → UI Component (calls handler from hook)
  → Hook (useMutation or event handler)
  → api/ function (HTTP call via core/http Axios instance)
  → Backend responds
  → TanStack Query updates cache
  → queryClient.invalidateQueries triggers refetch where needed
  → React re-renders UI with fresh data from useQuery
```

---

## State Management Strategy

| State Type | Tool | Location |
|---|---|---|
| Server data (lists, detail, totals) | TanStack Query `useQuery` | `domains/X/hooks/` |
| Write operations | TanStack Query `useMutation` | `domains/X/hooks/` |
| Transient UI state (open/close, selected tab) | `useState` / `useReducer` | Hook or component |
| Shared client state within a domain | Zustand store | `domains/X/hooks/` or `domains/X/store.ts` |
| Cross-domain shared state | Zustand store in `core/` or cache invalidation | `core/` |

**No global Zustand store that spans the entire application.** Zustand stores must be scoped to the smallest boundary that makes sense.

---

## Authentication Flow (HttpOnly Cookie)

The backend issues the access token in an HttpOnly cookie (`fms_at`). The frontend never reads or stores the token manually.

- The Axios instance in `core/http/` is configured with `withCredentials: true`.
- On 401 responses, the Axios interceptor attempts a silent token refresh via the refresh endpoint.
- If the refresh succeeds, the original request is retried automatically.
- If the refresh fails, the interceptor clears the auth state and redirects to the login page.

**The frontend never calls `localStorage` or `sessionStorage` to store auth tokens.**

---

## Styling Architecture

Styling is done exclusively with CSS Modules.

**Global files (in `app/styles/`):**
- `tokens.css` — All CSS Custom Properties (design tokens: colors, spacing, radii, typography, shadows, z-index)
- `reset.css` — Browser reset / base styles
- `global.css` — Root-level styles; imports tokens and reset

**Component-level (co-located `.module.css`):**
- Class names use `camelCase`
- Consume tokens via `var(--token-name)`
- Multi-class composition uses `clsx` in TypeScript or `composes` in CSS

**Prohibited in component code:**
- `style={{ }}` inline styles (unless driven by a purely dynamic runtime value with no CSS equivalent)
- Global class selectors outside module files
- Tailwind utility classes at component level

---

## Error Handling Strategy

| Error Type | Handling Mechanism |
|---|---|
| Network / HTTP errors | Axios interceptor → normalized `ApiError` → TanStack Query `error` state |
| Business rule violations (HTTP 400) | Parsed in `api/` layer → error object with `code` field → displayed via Sonner or inline form error |
| Unexpected rendering errors | React `Error Boundary` at domain page level |
| Auth expiration (401) | Axios interceptor → silent refresh attempt → redirect to login on failure |

**Rules:**
- Never swallow errors silently.
- Never show raw HTTP status codes to the user — map to user-friendly messages in `ui/`.
- `Error Boundaries` are mandatory at every domain page.

**Libs**
- react-hook-form
- react-router-dom
- zod
- zustand
- recharts
- axios
- sass
