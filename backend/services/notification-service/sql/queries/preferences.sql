-- name: GetPreferences :one
SELECT * FROM notification_preferences WHERE user_id = $1;

-- name: UpsertPreferences :one
INSERT INTO notification_preferences (user_id, email_enabled, push_enabled)
VALUES ($1, $2, $3)
ON CONFLICT (user_id) DO UPDATE
SET email_enabled = EXCLUDED.email_enabled,
    push_enabled = EXCLUDED.push_enabled
RETURNING *;
