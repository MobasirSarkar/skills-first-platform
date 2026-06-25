# Platform Architecture

## Core Principles

1. Hide years of experience during evaluation
2. Hide degree and previous company
3. Measure demonstrated capability
4. Allow AI usage
5. Evaluate reasoning, debugging, architecture, communication, delivery
6. Use real-world engineering simulations instead of LeetCode

---

## Transport Layer: ConnectRPC

Browsers cannot speak raw gRPC (HTTP/2 framing not exposed to JS). We use **ConnectRPC** (by Buf):

- `.proto` files are source of truth for every API + event payload
- `buf generate` produces Go server stubs (`connect-go`) and TypeScript clients (`connect-es`)
- Services speak **gRPC** to each other; browsers use **Connect/gRPC-Web** protocol on the same handlers
- `@connectrpc/connect-query` binds generated clients to TanStack Query

---

## Services

```
Identity Service   :8001  Auth: register, login, JWT, refresh, roles
Candidate Service  :8002  Candidate + capability profile + history
Assessment Service :8003  Assessments, tasks, resources, submissions
Scoring Service    :8004  AI evaluation + capability engine + NATS worker
Recruiter Service  :8005  Companies, jobs, candidate discovery
Notification Svc   :8006  Email, push, webhooks
```

---

## AI Scoring Pipeline

```
Submission
  └── assessment.submitted (NATS)
       └── Scoring Worker consumes
            └── pkg/llm.Provider.Complete()  ← any provider/model/key
                 └── Structured JSON response
                      └── Capability Engine updates scores/confidence
                           └── capability.updated (NATS)
                                └── Notification Service reacts
```

Provider config: `LLM_PROVIDER=anthropic|openai|openai-compatible|mock`

---

## Event Flow

| Event | Producer | Consumer |
|---|---|---|
| `candidate.created` | candidate-service | notification-service |
| `assessment.started` | assessment-service | scoring-service |
| `assessment.submitted` | assessment-service | scoring-service |
| `evaluation.completed` | scoring-service | candidate-service |
| `capability.updated` | candidate-service | notification-service |

All event payloads are Protobuf messages from `proto/`.

---

## Database Strategy

One PostgreSQL instance, one database per service:

```
skills_identity   → identity-service
skills_candidate  → candidate-service
skills_assessment → assessment-service
skills_scoring    → scoring-service
skills_recruiter  → recruiter-service
skills_notification → notification-service
```

Services never cross database boundaries. Splitting to separate clusters later = config change only.

---

## Observability

Every request must show:
- Trace in **Tempo**
- Logs in **Loki** with matching `trace_id`
- Metrics in **Prometheus/Grafana**

OTel wired via `pkg/telemetry`. `interceptor.OTel()` instruments every RPC automatically.
