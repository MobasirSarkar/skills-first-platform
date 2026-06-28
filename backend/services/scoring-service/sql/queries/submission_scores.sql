-- name: CreateScore :one
INSERT INTO submission_scores (submission_id, candidate_id, overall_score, status, llm_provider, llm_model, evaluated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: GetScoreBySubmissionID :one
SELECT * FROM submission_scores WHERE submission_id = $1;

-- name: UpdateScore :exec
UPDATE submission_scores
SET overall_score = $1, status = $2, llm_provider = $3, llm_model = $4, evaluated_at = $5
WHERE id = $6;

-- name: CountScoresByCandidateID :one
SELECT COUNT(*) FROM submission_scores WHERE candidate_id = $1;

-- name: ListScoresByCandidateID :many
SELECT * FROM submission_scores
WHERE candidate_id = $1
ORDER BY evaluated_at DESC NULLS LAST, id DESC
LIMIT $2 OFFSET $3;
