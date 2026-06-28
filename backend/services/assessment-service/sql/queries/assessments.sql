-- name: CreateAssessmentRow :one
INSERT INTO assessments (id, title, description, difficulty, duration_minutes, category, created_at)
VALUES (COALESCE(NULLIF($1, '')::uuid, gen_random_uuid()), $2, $3, $4, $5, $6, COALESCE($7::timestamptz, now()))
RETURNING *;

-- name: GetAssessmentByID :one
SELECT * FROM assessments WHERE id = $1;

-- name: CountAssessments :one
SELECT COUNT(*) FROM assessments
WHERE ($1::text = '' OR category = $1)
  AND ($2::int = 0 OR difficulty >= $2)
  AND ($3::int = 0 OR difficulty <= $3);

-- name: ListAssessments :many
SELECT * FROM assessments
WHERE ($1::text = '' OR category = $1)
  AND ($2::int = 0 OR difficulty >= $2)
  AND ($3::int = 0 OR difficulty <= $3)
ORDER BY created_at DESC
LIMIT $4 OFFSET $5;
