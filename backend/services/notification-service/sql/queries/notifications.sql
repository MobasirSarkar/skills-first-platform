-- name: CreateNotification :one
INSERT INTO notifications (user_id, type, title, body)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: CountUnreadNotifications :one
SELECT COUNT(*) FROM notifications WHERE user_id = $1 AND read_at IS NULL;

-- name: CountNotifications :one
SELECT COUNT(*) FROM notifications
WHERE user_id = $1 AND ($2 = false OR read_at IS NULL);

-- name: ListNotifications :many
SELECT * FROM notifications
WHERE user_id = $1 AND ($2 = false OR read_at IS NULL)
ORDER BY created_at DESC
LIMIT $3 OFFSET $4;

-- name: MarkNotificationsRead :many
UPDATE notifications
SET read_at = now()
WHERE user_id = $1 AND id = ANY($2::uuid[]) AND read_at IS NULL
RETURNING id;
