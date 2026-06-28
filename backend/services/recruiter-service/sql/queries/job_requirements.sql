-- name: CreateJobRequirement :one
INSERT INTO job_requirements (job_id, dimension, min_score, required)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: ListJobRequirementsByJob :many
SELECT * FROM job_requirements WHERE job_id = $1;

-- name: BatchListJobRequirements :many
SELECT * FROM job_requirements WHERE job_id = ANY($1::uuid[]);
