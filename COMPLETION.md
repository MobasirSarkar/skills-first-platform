# Skills-First Platform — Session Handoff

Pick up here when a new Claude session starts. Read this first, then read `CLAUDE.md`.

---

## Current Status

| Phase | Status | Notes |
|---|---|---|
| 0 — Monorepo foundation | ✅ Done | pnpm, Turborepo, go.work, Biome, Docker Compose, CLAUDE.md |
| 1 — Proto contracts | ✅ Done | 7 proto files, buf lint clean, codegen wired |
| 2 — Shared Go libs (`pkg/`) | ✅ Done | All pkg tests pass: logger, apperr, llm (15t), config, database, nats, telemetry, interceptor |
| 3 — Design system | ✅ Done | 20+ components in `packages/ui`, TypeScript clean, fonts wired in `apps/web` |
| 4 — Services | ✅ Done | All 6 services compile + service tests pass. Migrations written. |
| 5 — Ingress + inter-service auth | ✅ Done | `infra/kubernetes/ingress.yaml` + `services.yaml`. Internal procedures skip auth. |
| 6 — Frontend (`apps/web`) | ✅ Done | 12 routes built, TypeScript clean, `next build` passes. |
| 7 — Admin Console (`apps/admin`) | ✅ Done | Zustand context, shadcn Card reuse, Zod forms, semantic HTML. |
| 8 — Playwright e2e vertical slice | ✅ Done | `apps/web/e2e/vertical-slice.spec.ts` (332 lines, mocked RPCs). |

---

## What's verified

```bash
go build github.com/skills-first/platform/services/...   # clean
go test github.com/skills-first/platform/services/...    # all pass
go test github.com/skills-first/platform/pkg/...         # all pass
pnpm lint                                                  # clean (80 files)
# apps/web TypeScript
apps/web/node_modules/.bin/tsc --noEmit                   # clean
# apps/web build
cd apps/web && node_modules/.bin/next build               # 12 routes, no errors
# apps/admin build
cd apps/admin && node_modules/.bin/next build             # clean
```

---

## What actually remains

### 1. Playwright e2e needs real infra to run end-to-end

The spec at `apps/web/e2e/vertical-slice.spec.ts` uses `page.route()` interceptors (mocked RPCs). It runs against the Next.js dev server with no real services needed. To convert to real-service e2e:

```bash
pnpm infra:up                          # Postgres + NATS + OTel
# start all 6 services
pnpm playwright test                   # run the spec
```

Currently the spec is browser-level with mocked gRPC responses — good for CI without infra. If real e2e is wanted, replace `page.route()` mocks with real service calls.

### 2. Docker images not built

`infra/kubernetes/services.yaml` references images like `ghcr.io/skills-first/platform/identity-service:latest`. No `Dockerfile` per service yet, no CI pipeline to build and push them.

To add Dockerfiles, create `infra/docker/<service-name>.Dockerfile` for each service using a multi-stage Go build:

```dockerfile
FROM golang:1.26-alpine AS builder
WORKDIR /app
COPY go.work go.work.sum ./
COPY pkg/ pkg/
COPY gen/ gen/
COPY services/identity-service/ services/identity-service/
RUN go build -o /identity-service ./services/identity-service/cmd/server

FROM alpine:3.20
WORKDIR /app
COPY --from=builder /identity-service .
COPY services/identity-service/sql/migrations/ sql/migrations/
EXPOSE 8081
CMD ["./identity-service"]
```

### 3. CI/CD pipeline

No GitHub Actions workflow yet. Needed:
- `go build`, `go test ./...` on PRs
- `pnpm lint`, `pnpm build` on PRs
- Docker build + push to GHCR on merge to main
- `kubectl apply` on tagged releases

### 4. `/healthz` endpoint on services

The k8s `readinessProbe`/`livenessProbe` hit `/healthz` but no handler is wired for it. Add to each service's `cmd/server/main.go`:

```go
mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
    w.WriteHeader(http.StatusOK)
})
```

### 5. Kubernetes Secrets

`services.yaml` references `secretKeyRef` for DB URLs, JWT secrets, LLM API keys. These Secrets don't exist yet. Create them:

```bash
kubectl -n skills-first create secret generic shared-secrets \
  --from-literal=jwt-secret="<32-char-secret>"

kubectl -n skills-first create secret generic identity-service-secrets \
  --from-literal=database-url="postgres://..." \
  --from-literal=jwt-secret="<same-secret>"

# repeat for each service
```

Or use External Secrets Operator / Vault for production.

---

## Architecture summary

```
Browser ──→ NGINX Ingress ──→ /skills.auth.v1.*      → identity-service:8081
                           ──→ /skills.candidate.v1.* → candidate-service:8082
                           ──→ /skills.assessment.v1.* → assessment-service:8083
                           ──→ /skills.scoring.v1.*   → scoring-service:8084
                           ──→ /skills.recruiter.v1.* → recruiter-service:8085
                           ──→ /skills.notification.v1.* → notification-service:8086

Internal (no JWT required):
  scoring-service    → assessment-service/GetSubmission
  scoring-service    → candidate-service/UpdateCapabilityScores
  recruiter-service  → candidate-service/GetCandidate, GetCapabilityProfile
  candidate-service  ← (CreateCandidate is public — called post-registration)

NATS event flow:
  identity-service  → identity.user.registered
  assessment-service → assessment.started, assessment.submitted
  scoring-service    → evaluation.completed  (consumes: assessment.submitted)
  candidate-service  → candidate.created, candidate.capability_updated
  notification-service               (consumes: evaluation.completed, candidate.capability_updated)
```

---

## Inter-service auth design

Procedures that skip JWT validation (set in `skipProcedures` of `interceptor.Auth`):

**assessment-service:**
- `ListAssessments`, `GetAssessment` — public catalogue browsing
- `GetSubmission` — called internally by scoring-service (no user JWT in NATS consumer context)

**candidate-service:**
- `CreateCandidate` — called post-registration from browser (user not yet "logged in" to candidate-service)
- `GetCandidate`, `GetCapabilityProfile` — called by recruiter-service (recruiter JWT is valid on recruiter-service, not candidate-service)
- `UpdateCapabilityScores` — internal only; called by scoring-service

All other RPCs require a valid JWT issued by identity-service.

---

## Known gotchas (hard lessons from this session)

### Go SDK versions

**Anthropic SDK v1.51.1** — no `anthropic.F()` wrappers:
```go
client := anthropic.NewClient(option.WithAPIKey(key)) // value, not *Client
params := anthropic.MessageNewParams{
    Model:     string(model),
    MaxTokens: 1024,
    Messages:  []anthropic.MessageParam{anthropic.NewUserMessage(anthropic.NewTextBlock(text))},
}
// msg.Content[i].Type == "text"; use strings.Builder not +=
```

**OpenAI SDK v1.12.0:**
```go
client := openai.NewClient(option.WithAPIKey(key)) // value, not *Client
params := openai.ChatCompletionNewParams{
    Model:     model,
    MaxTokens: openai.Int(1024), // param.Opt[int64]
    Messages: []openai.ChatCompletionMessageParamUnion{
        openai.SystemMessage(systemPrompt),
        openai.UserMessage(userPrompt),
    },
}
// chat.Usage.PromptTokens, chat.Usage.CompletionTokens
```

### pkg/llm import cycle

All adapters live in `package llm` directly (`adapter_anthropic.go`, `adapter_openai.go`, `adapter_mock.go`). `pkg/llm/adapters/` sub-package is intentionally empty stubs. Do not move code back there.

### go.mod / go work

Never `go mod tidy` inside a service. Run `go work sync` from repo root — per-module tidy fetches workspace-local modules from the internet.

### pgconn unique violation

```go
func isUniqueViolation(err error) bool {
    var pgErr *pgconn.PgError
    return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
```

### NATS nil guard

`pkgnats.NewPublisher(nil)` panics. Always check the error and fall back to `events.NewPublisher(nil)`.

### TypeScript

- `exactOptionalPropertyTypes` on → `checked={checked ?? false}` for Radix CheckboxItem
- `FormField` needs `ControllerProps<TFieldValues, TName>` not `UseControllerProps`
- `ComponentPropsWithoutRef` is from React, not react-hook-form

### h2c deprecation warnings

`golang.org/x/net/http2/h2c` shows deprecation warnings in Go 1.26+ (native h2c support added to `http.Server`). Not errors — all 6 services still build and run correctly. Upgrade path: set `srv.Protocols = &http.Protocols{HTTP1: true, HTTP2: true}` and remove the h2c wrapper.

---

## Session context

Full transcript: `C:\Users\mobas\.claude\projects\C--Users-mobas-projects\33143fca-ad7b-4b76-8e09-f23dd82aeeb5.jsonl`

Memory files: `C:\Users\mobas\.claude\projects\C--Users-mobas-projects\memory\`
