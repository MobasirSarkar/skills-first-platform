-- name: UpsertTaskSubmission :one
INSERT INTO task_submissions (submission_id, task_id, content, submission_type)
VALUES ($1, $2, $3, $4)
ON CONFLICT (submission_id, task_id)
DO UPDATE SET content = EXCLUDED.content, submission_type = EXCLUDED.submission_type
RETURNING id;

-- name: ListTaskSubmissionsBySubmission :many
SELECT * FROM task_submissions WHERE submission_id = $1;

-- name: BatchListTaskSubmissionsBySubmissions :many
SELECT * FROM task_submissions WHERE submission_id = ANY($1::uuid[]);
