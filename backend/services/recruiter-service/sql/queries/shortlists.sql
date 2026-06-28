-- name: CreateShortlist :one
INSERT INTO shortlists (job_id, candidate_id)
VALUES ($1, $2)
RETURNING id, created_at;

-- name: IsCandidateShortlisted :one
SELECT EXISTS(SELECT 1 FROM shortlists WHERE job_id = $1 AND candidate_id = $2);
