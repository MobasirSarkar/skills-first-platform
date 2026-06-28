-- name: CreateCandidate :one
INSERT INTO candidates (id, full_name, email, bio, location)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetCandidateByID :one
SELECT * FROM candidates WHERE id = $1;

-- name: GetCandidateByEmail :one
SELECT * FROM candidates WHERE email = $1;

-- name: UpdateCandidate :one
UPDATE candidates SET bio = $2, location = $3, updated_at = now()
WHERE id = $1
RETURNING *;
