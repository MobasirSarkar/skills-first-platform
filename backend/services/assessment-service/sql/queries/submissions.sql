-- name: CreateSubmission :one
INSERT INTO submissions (id, assessment_id, candidate_id, status, started_at, submitted_at)
VALUES (COALESCE(NULLIF($1, '')::uuid, gen_random_uuid()), $2, $3, $4, $5, $6)
RETURNING id, started_at;

-- name: GetSubmissionByID :one
SELECT * FROM submissions WHERE id = $1;

-- name: CountSubmissionsByCandidateID :one
SELECT COUNT(*) FROM submissions WHERE candidate_id = $1;

-- name: ListSubmissionsByCandidateID :many
SELECT * FROM submissions
WHERE candidate_id = $1
ORDER BY started_at DESC
LIMIT $2 OFFSET $3;

-- name: UpdateSubmissionStatus :exec
UPDATE submissions SET status = $1, submitted_at = $2 WHERE id = $3;
