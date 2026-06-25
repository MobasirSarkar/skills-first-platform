# Capability Scoring Engine Specification v1

## Objective

Convert assessment performance into trusted capability scores.

---

## Candidate Capability Model

```
Candidate
  └── Capability
        ├── Score (0–100)
        ├── Confidence (0.0–1.0)
        ├── Evidence Count
        └── Last Evaluated
```

---

## Weighted Aggregation

Recent assessments receive higher weight; older assessments decay.

```
Assessment A (6 months old) → Weight 0.5
Assessment B (1 month old)  → Weight 1.0
```

---

## Confidence Calculation

| Assessments | Confidence |
|---|---|
| 1 | 0.25 |
| 5 | 0.60 |
| 15 | 0.85 |
| 30 | 0.95 |

Inputs: assessment count · diversity · difficulty distribution · live validation results.

---

## Capability Update Formula

```
New Score = Weighted(Historical Score) × Weighted(New Assessment)
```

---

## Evidence Sources

Assessment Submission · Live Session · Peer Review · Employer Feedback · Open Source Verification · Portfolio Review

---

## Trust Signals

Repeated Performance · Cross-Assessment Consistency · Live Validation · Independent Reviews · Employer Outcomes

---

## Fraud Signals

Repeated identical responses · Copy-paste patterns · Prompt injection attempts · Inconsistent live performance · Suspicious assessment timing

---

## Recruiter View

```
Backend Engineering
Overall Score: 88        Confidence: High

Capabilities
  Debugging:              91
  Database Engineering:   84
  API Design:             87
  Distributed Systems:    81
  Communication:          90
```

---

## Long-Term Outcome Model

Collect: assessment score · hiring decision · job performance · retention · promotion rate.

**Goal:** Assessment Score should correlate more strongly with Job Performance than Years of Experience or Resume Quality.

---

## Ultimate Platform Metric

**Capability Prediction Accuracy** measured against: interview success · hiring success · 6-month performance · 12-month performance · retention.
