-- name: CreateTask :one
INSERT INTO tasks (id, assessment_id, description, "order", submission_type)
VALUES (COALESCE(NULLIF($1, '')::uuid, gen_random_uuid()), $2, $3, $4, $5)
RETURNING *;

-- name: ListTasksByAssessment :many
SELECT * FROM tasks WHERE assessment_id = $1 ORDER BY "order" ASC;
