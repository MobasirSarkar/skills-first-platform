-- name: CreateResource :one
INSERT INTO resources (id, assessment_id, name, type, content)
VALUES (COALESCE(NULLIF($1, '')::uuid, gen_random_uuid()), $2, $3, $4, $5)
RETURNING *;

-- name: ListResourcesByAssessment :many
SELECT * FROM resources WHERE assessment_id = $1;
