# Skills-First Hiring Platform

A hiring platform that predicts engineering capability from real-world simulations — not resumes or LeetCode. Candidates take scenario-based assessments (incident simulations, architecture reviews, code reviews) and receive AI-scored capability profiles across 9 engineering dimensions. Recruiters search candidates by capability scores rather than credentials.

---

## Architecture

```
Browser ──→ NGINX Ingress ──→ Go ConnectRPC services (gRPC/Connect protocol)
                                      │
                               PostgreSQL (per-service DB)
                               NATS JetStream (async events)
                               OpenTelemetry → Tempo / Loki / Prometheus / Grafana
```

**6 microservices** — each owns its own database schema, publishes/consumes NATS events:

| Service | Port | Responsibility |
|---|---|---|
| `identity-service` | 8001 | Registration, login, JWT, refresh tokens |
| `candidate-service` | 8002 | Candidate profiles, capability scores, submission history |
| `assessment-service` | 8003 | Assessment catalogue, tasks, resources, submissions |
| `scoring-service` | 8004 | AI evaluation via LLM, capability engine, NATS worker |
| `recruiter-service` | 8005 | Companies, job postings, blinded candidate search |
| `notification-service` | 8006 | In-app notifications, user preferences |

**Frontend apps:**
- `apps/web` — Next.js 16, candidate + recruiter flows
- `apps/admin` — Admin console

**Shared libraries (`pkg/`):** logger (zap), config, database (pgx), NATS, LLM provider abstraction, Connect interceptors (auth/logging/tracing/recovery), apperr

**Design system (`packages/ui`):** 20+ Radix-based components, Tailwind token system, `DataTable<TData, TValue>` with TanStack Table, Framer Motion animations

---

## Prerequisites

| Tool | Version | Install |
|---|---|---|
| Go | 1.26+ | [go.dev/dl](https://go.dev/dl) |
| Node.js | 20+ | [nodejs.org](https://nodejs.org) |
| pnpm | 11+ | `npm i -g pnpm` |
| Docker + Compose | latest | [docker.com](https://docker.com) |
| buf | latest | `npm i -g @bufbuild/buf` |

---

## Local setup

### 1. Clone and install JS dependencies

```bash
git clone <repo-url>
cd skills-first-platform
pnpm install
```

`pnpm install` sets up the Husky pre-commit hook automatically via the `prepare` script.

### 2. Start infrastructure

```bash
pnpm infra:up
```

This starts:
- **PostgreSQL** on `localhost:5432` — creates all 6 databases via `infra/compose/init-dbs.sql`
- **NATS** (JetStream) on `localhost:4222`
- **OpenTelemetry Collector** on `localhost:4317` (gRPC) / `4318` (HTTP)
- **Tempo** (traces) on `localhost:3200`
- **Loki** (logs) on `localhost:3100`
- **Prometheus** (metrics) on `localhost:9090`
- **Grafana** (dashboards) on `localhost:3001`

Check it started:
```bash
docker compose -f infra/compose/docker-compose.yml ps
```

### 3. Set environment variables

```bash
cp .env.example .env
```

Edit `.env` — minimum required:

```env
# Shared JWT secret (same value across all services)
JWT_SECRET=your-secret-at-least-32-chars-long

# LLM provider for scoring-service
LLM_PROVIDER=anthropic
LLM_API_KEY=sk-ant-...
LLM_MODEL=claude-sonnet-4-6

# Service-to-service addresses
ASSESSMENT_SERVICE_ADDR=http://localhost:8083
CANDIDATE_SERVICE_ADDR=http://localhost:8082
```

Each service also needs a `DATABASE_URL`. The compose init script creates the databases — set the URLs in `.env` per service:

```env
# Run each service with its own DATABASE_URL
# skills_identity, skills_candidate, skills_assessment,
# skills_scoring, skills_recruiter, skills_notification
DATABASE_URL=postgres://postgres:postgres@localhost:5432/skills_<service>
```

### 4. Run the services

Open 6 terminals (or use [overmind](https://github.com/DarthSim/overmind) / [process-compose](https://github.com/F1bonacc1/process-compose)):

```bash
# identity-service (port 8081)
cd services/identity-service && DATABASE_URL=postgres://postgres:postgres@localhost:5432/skills_identity go run ./cmd/server

# candidate-service (port 8082)
cd services/candidate-service && DATABASE_URL=postgres://postgres:postgres@localhost:5432/skills_candidate go run ./cmd/server

# assessment-service (port 8083)
cd services/assessment-service && DATABASE_URL=postgres://postgres:postgres@localhost:5432/skills_assessment go run ./cmd/server

# scoring-service (port 8084)
cd services/scoring-service && DATABASE_URL=postgres://postgres:postgres@localhost:5432/skills_scoring go run ./cmd/server

# recruiter-service (port 8085)
cd services/recruiter-service && DATABASE_URL=postgres://postgres:postgres@localhost:5432/skills_recruiter go run ./cmd/server

# notification-service (port 8086)
cd services/notification-service && DATABASE_URL=postgres://postgres:postgres@localhost:5432/skills_notification go run ./cmd/server
```

Each service runs database migrations on startup automatically.

### 5. Start the web app

```bash
cd apps/web && pnpm dev
# → http://localhost:3000
```

Admin console:
```bash
cd apps/admin && pnpm dev
# → http://localhost:3002
```

---

## NATS event flow

```
Register candidate
  → identity-service publishes  identity.user.registered

Take assessment → Submit
  → assessment-service publishes  assessment.started
  → assessment-service publishes  assessment.submitted

scoring-service (NATS consumer) receives assessment.submitted
  → fetches submission from assessment-service (gRPC)
  → calls LLM for AI evaluation
  → persists dimension scores
  → publishes  evaluation.completed
  → calls candidate-service to update capability profile (gRPC)
  → candidate-service publishes  candidate.capability_updated

notification-service (NATS consumer)
  → consumes evaluation.completed  → sends in-app notification
  → consumes candidate.capability_updated → sends profile-updated notification
```

---

## LLM provider configuration

The scoring service uses a universal LLM abstraction (`pkg/llm`). Switch provider entirely via env:

```env
# Anthropic (default)
LLM_PROVIDER=anthropic
LLM_API_KEY=sk-ant-...
LLM_MODEL=claude-sonnet-4-6

# OpenAI
LLM_PROVIDER=openai
LLM_API_KEY=sk-...
LLM_MODEL=gpt-4o

# Any OpenAI-compatible endpoint (Groq, Together, Ollama, etc.)
LLM_PROVIDER=openai-compatible
LLM_API_KEY=...
LLM_MODEL=llama-3.3-70b
LLM_BASE_URL=https://api.groq.com/openai/v1

# No-op mock (CI without LLM credentials, deterministic tests)
LLM_PROVIDER=mock
```

---

## Development commands

```bash
# Biome strict lint (no `any`, unused imports, etc.)
pnpm lint
pnpm lint:fix          # auto-fix safe issues

# Go: test all services + pkg (in-memory fakes, no DB needed)
pnpm go:test

# Go: vet
pnpm go:vet

# Go: build all services
pnpm go:build

# Regenerate Go + TS clients from proto files
pnpm proto:generate

# Lint proto files
pnpm proto:lint

# Check for breaking changes against main
pnpm proto:breaking

# Stop infrastructure
pnpm infra:down
```

---

## Pre-commit hook

Husky runs automatically on every `git commit`, on any branch:

1. **Biome lint** — blocks on `any`, unused vars, lint violations
2. **`go vet`** — blocks on Go static analysis failures
3. **`go test`** — runs all service + pkg tests; blocks on failures

The commit is rejected if any check fails.

---

## Running tests

```bash
# All Go tests (no infrastructure needed — in-memory fakes)
pnpm go:test

# TypeScript type-check
cd apps/web && node_modules/.bin/tsc --noEmit
cd apps/admin && node_modules/.bin/tsc --noEmit

# Playwright e2e (needs apps/web dev server running on localhost:3000)
cd apps/web && pnpm exec playwright test
```

---

## Proto changes

All API types and NATS event payloads live in `proto/`. After any edit:

```bash
pnpm proto:lint         # validate .proto files
pnpm proto:generate     # regenerate gen/proto/go/ and packages/api/src/
```

Never edit files under `gen/` or `packages/api/src/` — they are codegen output and will be overwritten.

---

## Observability (local)

| Tool | URL | Credentials |
|---|---|---|
| Grafana | http://localhost:3001 | admin / admin |
| Prometheus | http://localhost:9090 | — |
| Tempo (traces) | http://localhost:3200 | — |
| Loki (logs) | via Grafana Explore | — |
| NATS monitoring | http://localhost:8222 | — |

Every request produces a trace in Tempo, structured logs in Loki (correlated by `trace_id`), and metrics in Prometheus. All three are linked inside Grafana.

---

## Kubernetes (production)

Manifests live in `infra/kubernetes/`:
- `ingress.yaml` — NGINX ingress routing Connect paths to services
- `services.yaml` — Namespace, Deployments, Services for all 6 services + NATS

Create secrets before applying:

```bash
# Shared JWT secret
kubectl -n skills-first create secret generic shared-secrets \
  --from-literal=jwt-secret="<32-char-secret>"

# Per-service DB + LLM secrets
kubectl -n skills-first create secret generic scoring-service-secrets \
  --from-literal=database-url="postgres://..." \
  --from-literal=llm-api-key="sk-ant-..."

# identity-service needs its own jwt-secret too
kubectl -n skills-first create secret generic identity-service-secrets \
  --from-literal=database-url="postgres://..." \
  --from-literal=jwt-secret="<same-32-char-secret>"

# repeat database-url secrets for remaining services
```

Apply manifests:

```bash
kubectl apply -f infra/kubernetes/services.yaml
kubectl apply -f infra/kubernetes/ingress.yaml
```

Docker images are built and pushed to GHCR automatically on merge to `main` by `.github/workflows/ci.yml`.

---

## Tech stack

**Backend:** Go 1.26 · ConnectRPC · Protobuf · pgx/v5 · PostgreSQL · NATS JetStream · Uber zap · OpenTelemetry

**Frontend:** Next.js 16 · React 19 · TypeScript strict · Tailwind CSS · Radix UI · TanStack Query · TanStack Table · connect-es · Zustand · React Hook Form · Zod · Framer Motion

**Tooling:** pnpm · Turborepo · Biome · Buf · Husky · Docker Compose · GitHub Actions · Kubernetes
