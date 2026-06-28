-- name: UpsertCapabilityScore :one
INSERT INTO capability_scores (candidate_id, dimension, score, confidence, evidence_count, last_evaluated_at)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (candidate_id, dimension) DO UPDATE
  SET score = EXCLUDED.score,
      confidence = EXCLUDED.confidence,
      evidence_count = capability_scores.evidence_count + 1,
      last_evaluated_at = EXCLUDED.last_evaluated_at
RETURNING *;

-- name: ListCapabilityScoresByCandidate :many
SELECT * FROM capability_scores WHERE candidate_id = $1;

-- name: GetCapabilityScoreByDimension :one
SELECT * FROM capability_scores WHERE candidate_id = $1 AND dimension = $2;
