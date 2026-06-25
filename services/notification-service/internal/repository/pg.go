package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/skills-first/platform/services/notification-service/internal/domain"
)

type pgNotificationRepo struct {
	pool *pgxpool.Pool
}

// NewNotificationRepo creates a Postgres-backed NotificationRepo.
func NewNotificationRepo(pool *pgxpool.Pool) NotificationRepo {
	return &pgNotificationRepo{pool: pool}
}

func (r *pgNotificationRepo) CreateNotification(ctx context.Context, n *domain.Notification) (*domain.Notification, error) {
	const q = `
		INSERT INTO notifications (user_id, type, title, body)
		VALUES ($1, $2, $3, $4)
		RETURNING id, user_id, type, title, body, read_at, created_at`

	row := r.pool.QueryRow(ctx, q, n.UserID, n.Type, n.Title, n.Body)
	out := &domain.Notification{}
	if err := row.Scan(&out.ID, &out.UserID, &out.Type, &out.Title, &out.Body, &out.ReadAt, &out.CreatedAt); err != nil {
		return nil, fmt.Errorf("CreateNotification: %w", err)
	}
	return out, nil
}

func (r *pgNotificationRepo) ListNotifications(ctx context.Context, userID string, unreadOnly bool, page, pageSize int) ([]*domain.Notification, int64, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	// 1. Get total unread count for this user
	const unreadQ = `SELECT COUNT(*) FROM notifications WHERE user_id = $1 AND read_at IS NULL`
	var unreadCount int64
	if err := r.pool.QueryRow(ctx, unreadQ, userID).Scan(&unreadCount); err != nil {
		return nil, 0, 0, fmt.Errorf("ListNotifications (unreadCount): %w", err)
	}

	// 2. Get total matching count
	const countQ = `
		SELECT COUNT(*) FROM notifications
		WHERE user_id = $1 AND ($2 = false OR read_at IS NULL)`
	var total int64
	if err := r.pool.QueryRow(ctx, countQ, userID, unreadOnly).Scan(&total); err != nil {
		return nil, 0, 0, fmt.Errorf("ListNotifications (total): %w", err)
	}

	// 3. Query paginated notifications
	const dataQ = `
		SELECT id, user_id, type, title, body, read_at, created_at
		FROM notifications
		WHERE user_id = $1 AND ($2 = false OR read_at IS NULL)
		ORDER BY created_at DESC
		LIMIT $3 OFFSET $4`

	rows, err := r.pool.Query(ctx, dataQ, userID, unreadOnly, pageSize, offset)
	if err != nil {
		return nil, 0, 0, fmt.Errorf("ListNotifications (query): %w", err)
	}
	defer rows.Close()

	var notifications []*domain.Notification
	for rows.Next() {
		n := &domain.Notification{}
		if err := rows.Scan(&n.ID, &n.UserID, &n.Type, &n.Title, &n.Body, &n.ReadAt, &n.CreatedAt); err != nil {
			return nil, 0, 0, fmt.Errorf("ListNotifications (scan): %w", err)
		}
		notifications = append(notifications, n)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, 0, fmt.Errorf("ListNotifications (rows.Err): %w", err)
	}

	return notifications, total, unreadCount, nil
}

func (r *pgNotificationRepo) MarkNotificationsRead(ctx context.Context, userID string, ids []string) (int32, error) {
	if len(ids) == 0 {
		return 0, nil
	}

	const q = `
		UPDATE notifications
		SET read_at = $1
		WHERE user_id = $2 AND id = ANY($3) AND read_at IS NULL`

	res, err := r.pool.Exec(ctx, q, time.Now(), userID, ids)
	if err != nil {
		return 0, fmt.Errorf("MarkNotificationsRead: %w", err)
	}
	return int32(res.RowsAffected()), nil
}

type pgPreferenceRepo struct {
	pool *pgxpool.Pool
}

// NewPreferenceRepo creates a Postgres-backed PreferenceRepo.
func NewPreferenceRepo(pool *pgxpool.Pool) PreferenceRepo {
	return &pgPreferenceRepo{pool: pool}
}

func (r *pgPreferenceRepo) GetPreferences(ctx context.Context, userID string) (*domain.NotificationPreferences, error) {
	const q = `
		SELECT id, user_id, email_enabled, push_enabled, created_at
		FROM notification_preferences
		WHERE user_id = $1`

	row := r.pool.QueryRow(ctx, q, userID)
	out := &domain.NotificationPreferences{}
	if err := row.Scan(&out.ID, &out.UserID, &out.EmailEnabled, &out.PushEnabled, &out.CreatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrPreferenceNotFound
		}
		return nil, fmt.Errorf("GetPreferences: %w", err)
	}
	return out, nil
}

func (r *pgPreferenceRepo) UpdatePreferences(ctx context.Context, p *domain.NotificationPreferences) (*domain.NotificationPreferences, error) {
	const q = `
		INSERT INTO notification_preferences (user_id, email_enabled, push_enabled)
		VALUES ($1, $2, $3)
		ON CONFLICT (user_id) DO UPDATE
		SET email_enabled = EXCLUDED.email_enabled,
		    push_enabled = EXCLUDED.push_enabled
		RETURNING id, user_id, email_enabled, push_enabled, created_at`

	row := r.pool.QueryRow(ctx, q, p.UserID, p.EmailEnabled, p.PushEnabled)
	out := &domain.NotificationPreferences{}
	if err := row.Scan(&out.ID, &out.UserID, &out.EmailEnabled, &out.PushEnabled, &out.CreatedAt); err != nil {
		return nil, fmt.Errorf("UpdatePreferences: %w", err)
	}
	return out, nil
}
