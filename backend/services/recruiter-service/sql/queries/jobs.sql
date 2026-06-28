-- name: CreateJob :one
INSERT INTO jobs (company_id, title, description, status)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetJob :one
SELECT * FROM jobs WHERE id = $1;

-- name: JobExists :one
SELECT EXISTS(SELECT 1 FROM jobs WHERE id = $1);

-- name: CountJobs :one
SELECT COUNT(*) FROM jobs
WHERE company_id = $1
  AND ($2::text = '' OR status = $2);

-- name: ListJobs :many
SELECT * FROM jobs
WHERE company_id = $1
  AND ($2::text = '' OR status = $2)
ORDER BY created_at DESC
LIMIT $3 OFFSET $4;
