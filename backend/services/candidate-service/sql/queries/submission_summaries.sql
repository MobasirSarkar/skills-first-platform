-- name: UpsertSubmissionSummary :exec
INSERT INTO submission_summaries (id, candidate_id, assessment_id, assessment_title, overall_score, submitted_at)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (id) DO UPDATE SET overall_score = EXCLUDED.overall_score;

-- name: CountSubmissionSummariesByCandidate :one
SELECT COUNT(*) FROM submission_summaries WHERE candidate_id = $1;

-- name: ListSubmissionSummariesByCandidate :many
SELECT * FROM submission_summaries
WHERE candidate_id = $1
ORDER BY submitted_at DESC
LIMIT $2 OFFSET $3;
