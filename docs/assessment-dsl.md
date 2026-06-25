# Assessment DSL Specification v1

## Goal

Structured format for defining engineering simulations.

---

## Assessment Structure

| Field | Description |
|---|---|
| `id` | Unique identifier |
| `title` | Human-readable title |
| `difficulty` | 1–10 |
| `duration_minutes` | Expected duration |
| `capabilities` | Capability mappings |
| `resources` | Attached files |
| `tasks` | Required work |
| `rubric` | Scoring rules |

---

## Example

```yaml
id: backend_api_latency_001
title: Checkout API Latency Incident
difficulty: 5
duration_minutes: 90

capabilities:
  - debugging
  - database_engineering
  - communication

resources:
  - logs.txt
  - traces.json
  - schema.sql

tasks:
  - identify_root_cause
  - explain_findings
  - propose_fix

rubric:
  debugging:
    weight: 50
  database_engineering:
    weight: 30
  communication:
    weight: 20
```

---

## Difficulty Model

| Level | Description |
|---|---|
| 1 | Single obvious issue |
| 5 | Multiple possible causes |
| 10 | Large-scale distributed failure |

---

## Assessment Categories

- Incident Simulation
- Architecture Review
- Code Review
- Feature Design
- Production Debugging
- Database Optimization
- Security Investigation
- Performance Investigation
- Reliability Engineering

---

## Resource Types

`logs` · `metrics` · `traces` · `database schema` · `source code` · `architecture diagrams` · `incident timelines` · `support tickets`

## Submission Types

`text` · `markdown` · `sql` · `code` · `architecture document` · `recorded explanation`

## Evaluation Criteria

Correctness · Investigation Quality · Reasoning Quality · Tradeoff Analysis · Communication · Delivery
