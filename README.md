# Skills-First Hiring Platform

Predict engineering capability from real-world simulations — not resumes, degrees, or years of experience.

## Stack

| Layer | Technology |
|---|---|
| Contracts | Protobuf · Buf · ConnectRPC |
| Backend | Go 1.26 · ConnectRPC · PostgreSQL · sqlc · pgx · NATS · Uber Zap · OpenTelemetry |
| Frontend | Next.js 16 · React 19 · TypeScript (strict) · TailwindCSS · shadcn/Radix · TanStack Query · TanStack Table · Zustand · Framer Motion · GSAP |
| Tooling | pnpm · Turborepo · Biome (strict) · buf · Docker Compose · Kubernetes |
| Observability | Prometheus · Grafana · Loki · Tempo |

## Quick start

```bash
# Prerequisites: Node 20+, Go 1.26+, pnpm, Docker
cp .env.example .env         # fill in secrets
pnpm infra:up                # Postgres + NATS + OTel + Grafana/Loki/Tempo
pnpm install                 # JS deps
pnpm proto:generate          # generate Go + TS from proto/
pnpm dev                     # all Next.js apps
# in separate terminals per service:
cd services/identity-service && go run ./cmd/server
```

## Project structure

See `CLAUDE.md` for the full repo map, conventions, and development guide.

## Services

| Service | Port | Responsibility |
|---|---|---|
| identity-service | :8001 | Auth: register, login, JWT, refresh, roles |
| candidate-service | :8002 | Candidate + capability profiles |
| assessment-service | :8003 | Assessments, tasks, resources, submissions |
| scoring-service | :8004 | AI evaluation + capability engine |
| recruiter-service | :8005 | Companies, jobs, candidate discovery |
| notification-service | :8006 | Email, push, webhooks |

All services speak ConnectRPC — callable from browsers (Connect protocol) and other services (gRPC).

## Design

- Fully themeable — all colors/spacing/fonts are CSS variable tokens
- Light + dark mode
- Responsive across all breakpoints
- Framer Motion + GSAP animations (respects `prefers-reduced-motion`)
