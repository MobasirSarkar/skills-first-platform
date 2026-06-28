# Skills-First Hiring Platform

Predicts engineering capability from real-world simulations, not resumes.
Full microservices · gRPC end-to-end via ConnectRPC · Go backend · Next.js frontend.

## Golden rules — non-negotiable

1. **Protos are the source of truth.** Never hand-write API or event types. Change `proto/`, run `pnpm proto:generate`, consume the generated Go/TS. Never edit files under `gen/` or `packages/api/src/` directly.
2. **No `any` in TypeScript — ever.** Biome enforces `noExplicitAny: error`. Use `unknown` + Zod narrowing at untyped boundaries. CI fails on violations.
3. **Every Go function takes `ctx context.Context` as its first parameter.** Log via `logger.FromContext(ctx)` (zap). No `log` package, no `fmt.Println`, no global logger in business code.
4. **Every function ships tests: happy path + granular edge cases.** Go = table-driven (`_test.go` next to source). Frontend = Vitest/RTL for components/hooks; Playwright for e2e.
5. **No hardcoded colors, spacing, or fonts in components.** Reference Tailwind semantic tokens only (`bg-background`, `text-muted-foreground`). Re-skinning = editing tokens in `packages/config/tailwind/`.
6. **Ask, don't assume.** Ambiguous requirement → ask before coding.

## Mandatory skills (invoke BEFORE writing code)

- Any **Go** work → invoke the `go-best-practices` skill.
- Any **React / Next.js** work → invoke the `react-best-practices` skill.

## Biome: strict mode

Config at root `biome.json`. All recommended rules + explicit `error` level for:
`noExplicitAny`, `noUnusedImports`, `noUnusedVariables`, `noNonNullAssertion`,
`noDoubleEquals`, `noImplicitAnyLet`, `useConst`, `useImportType`,
`noDangerouslySetInnerHtml`.
Run: `pnpm lint` · `pnpm lint:fix`.

## Repo map

```
proto/               Protobuf contracts (source of truth for APIs + events)
gen/proto/go/                Generated Go stubs (buf generate → do not edit)
frontend/packages/api/src/   Generated TS clients (buf generate → do not edit)

backend/
  services/
    identity-service/  Auth: register, login, JWT, refresh, roles, sessions
    candidate-service/ Candidate profile + capability profile + history
    assessment-service/ Assessments, tasks, resources, submissions
    scoring-service/   AI evaluation + capability engine + NATS worker
    recruiter-service/ Companies, jobs, candidate discovery
    notification-service/ Email, push, webhooks
  pkg/
    logger/            zap + context-bound logger (FromContext / IntoContext)
    telemetry/         OpenTelemetry setup (traces + metrics)
    config/            env/config loading + validation (viper)
    database/          pgx pool + golang-migrate runner
    nats/              JetStream publisher/consumer helpers
    redis/             Redis client — session store + API cache
    llm/               Universal LLM Provider abstraction + adapters
    interceptor/       Connect interceptors: auth, logging, recovery, otel
    apperr/            Typed domain errors ↔ Connect error codes

frontend/
  apps/web/            Next.js 16 — candidate + recruiter app
  apps/admin/          Admin console
  packages/
    ui/                Shared React component library (design system)
    config/            tsconfig presets + Tailwind token preset
    schemas/           Shared Zod schemas for non-proto boundaries
    api/               Generated TypeScript clients (connect-es)

infra/
  compose/           docker-compose.yml — full local stack
  kubernetes/        Prod manifests + NGINX ingress
  monitoring/        Prometheus rules, Grafana dashboards, Loki, Tempo

docs/                Design docs + ADRs
```

## Backend conventions (Go)

**Transport:** ConnectRPC (`connect-go`).
- Service ↔ service: gRPC
- Browser ↔ service: Connect/gRPC-Web protocol (same handler, no extra code)

**DB:** PostgreSQL + sqlc + pgx/v5. One DB per service; a service never touches another service's DB. Migrations via golang-migrate in `sql/migrations/`.

**Service internal layout** (identical across all 6 services):
```
cmd/server/main.go          wire: config, logger, db, nats, otel, connect server
internal/
  handler/                  Connect handler — implements generated service interface
  service/                  Business logic (ctx-first, deps injected, no global state)
  repository/               sqlc-generated queries over pgx pool
  domain/                   Entities + domain-level errors
  events/                   NATS publishers + consumers
  config/                   Service-specific config struct
sql/
  migrations/               golang-migrate up/down pairs (000001_init.up.sql etc.)
  queries/                  sqlc .sql files
gen/                        sqlc output — do not edit
sqlc.yaml
go.mod
```

**Errors:** domain errors in `internal/domain/errors.go`, mapped to Connect status codes in `pkg/apperr`. Never return raw DB errors over the wire.

**Logging:** `logger.FromContext(ctx)` returns `*zap.Logger` enriched with `service`, `request_id`, `trace_id`. The `interceptor.Logger()` Connect interceptor seeds the ctx logger for every RPC.

**Events:** NATS JetStream. Event payloads = Protobuf messages from `proto/`. Publishers in `internal/events/`, consumers started in `cmd/server/main.go`.

**AI scoring:** Scoring-service depends only on `pkg/llm.Provider` interface. Provider/model/API key/base-URL are config. Tests use `llm.NewMock(...)` — zero token cost.

**Tests:** Table-driven, `_test.go` next to source. Repositories tested against ephemeral Postgres (use `testcontainers-go`). Handlers tested via Connect test harness.

## Frontend conventions (Next.js / React / TypeScript)

**Data fetching:** `@connectrpc/connect-query` bound to TanStack Query. No bespoke fetch wrappers. No `any`.

**Client/UI state:** Zustand. Never mirror server-state into Zustand — that lives in TanStack Query cache.

**Forms + validation:** React Hook Form + Zod (`@hookform/resolvers/zod`). Every user input validated at the form boundary. Proto types cover the wire — Zod covers the form.

**Tables:** Generic `DataTable<TData, TValue>` in `packages/ui` wrapping TanStack Table. Use `ColumnDef<TData, TValue>[]` — no `any` in column definitions.

**Component reuse:** Always reach for `packages/ui` first (Button, Dialog, Modal, Drawer, Sheet, Toast, Tooltip, Tabs, Card, Badge, Avatar, Skeleton, Command, DataTable, Pagination, ThemeToggle). Add new shared primitives to `packages/ui`, not inline in app code.

**Theming:** CSS variable token system defined in `packages/config/tailwind/tokens.css`. Semantic tokens only — no hex in components. Light + dark via `next-themes` + `.dark` class. Tokens: `background, foreground, card, popover, primary, secondary, muted, accent, destructive, success, warning, border, input, ring` + `radius-{sm,md,lg,xl}` + `shadow-{xs,sm,md,lg,xl}`.

**Typography:** Self-hosted via `next/font/local` — three fonts exposed as CSS variables:
- `--font-display` — display headings
- `--font-sans` — body text
- `--font-mono` — code/numbers

**Motion:** Framer Motion for component enter/exit, layout animations, shared-element transitions. GSAP for scroll-driven / timeline sequences. Always guard with `useReducedMotion()`.

**Performance:** Follow `react-best-practices` skill — no waterfalls, minimize bundle size, prefer RSC/server actions, watch re-render boundaries.

**File naming:** React components = PascalCase. Utilities/hooks = camelCase. Route files = kebab-case (Next.js convention). Biome enforces this.

## Running locally

```bash
# 1. Start infrastructure
pnpm infra:up

# 2. Install JS deps
pnpm install

# 3. Generate proto stubs (requires buf)
pnpm proto:generate

# 4. Run all services (in separate terminals or use a process manager)
cd services/identity-service && go run ./cmd/server

# 5. Start web app
cd apps/web && pnpm dev
```

### Key commands

```bash
pnpm lint               # Biome strict lint (must be clean before any commit)
pnpm lint:fix           # Auto-fix lints
pnpm format             # Biome format
pnpm proto:lint         # Lint proto files (buf)
pnpm proto:generate     # Regenerate Go + TS clients from proto
pnpm proto:breaking     # Check for breaking proto changes vs main
pnpm go:test            # Run all Go tests
pnpm go:vet             # Go vet all packages
pnpm infra:up           # Start Docker stack (Postgres, NATS, OTel, Grafana, Loki, Tempo)
pnpm infra:down         # Stop Docker stack
```

## Observability

Every request must be traceable end-to-end:
- **Traces** → Jaeger/Tempo (OTLP via `infra/compose`)
- **Logs** → Loki (structured JSON from zap, correlated by `trace_id`)
- **Metrics** → Prometheus → Grafana

OTel is wired via `pkg/telemetry`. The `interceptor.OTel()` Connect interceptor instruments every RPC automatically.

## Proto conventions

- Package name: `skills.{domain}.v1`
- Message names: PascalCase nouns
- Service names: end in `Service` (e.g. `IdentityService`)
- RPC names: imperative verb + noun (e.g. `RegisterCandidate`, `GetCapabilityProfile`)
- All fields: snake_case
- Enums: SCREAMING_SNAKE_CASE with `UNSPECIFIED` zero value
- Timestamps: `google.protobuf.Timestamp`
- IDs: string (UUID)

## Database conventions

- All PKs: `UUID DEFAULT gen_random_uuid()`
- All timestamps: `TIMESTAMPTZ NOT NULL DEFAULT now()`
- Migration files: `{N}_description.{up,down}.sql` (6-digit zero-padded N)
- sqlc queries: annotated with `-- name: MethodName :one/:many/:exec`
- No ORM — sqlc only
