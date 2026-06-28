package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/skills-first/platform/services/notification-service/gen"
	"github.com/skills-first/platform/services/notification-service/internal/domain"
)

// --- NotificationRepo ---

type pgNotificationRepo struct {
	q *gen.Queries
}

func NewNotificationRepo(pool *pgxpool.Pool) NotificationRepo {
	return &pgNotificationRepo{q: gen.New(pool)}
}

func (r *pgNotificationRepo) CreateNotification(ctx context.Context, n *domain.Notification) (*domain.Notification, error) {
	row, err := r.q.CreateNotification(ctx, gen.CreateNotificationParams{
		UserID: n.UserID,
		Type:   n.Type,
		Title:  n.Title,
		Body:   n.Body,
	})
	if err != nil {
		return nil, fmt.Errorf("CreateNotification: %w", err)
	}
	return toDomainNotification(row), nil
}

func (r *pgNotificationRepo) ListNotifications(ctx context.Context, userID string, unreadOnly bool, page, pageSize int) ([]*domain.Notification, int64, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	offset := int32((page - 1) * pageSize)

	unreadCount, err := r.q.CountUnreadNotifications(ctx, userID)
	if err != nil {
		return nil, 0, 0, fmt.Errorf("ListNotifications unread count: %w", err)
	}

	total, err := r.q.CountNotifications(ctx, gen.CountNotificationsParams{
		UserID:  userID,
		Column2: unreadOnly,
	})
	if err != nil {
		return nil, 0, 0, fmt.Errorf("ListNotifications total count: %w", err)
	}

	rows, err := r.q.ListNotifications(ctx, gen.ListNotificationsParams{
		UserID:  userID,
		Column2: unreadOnly,
		Limit:   int32(pageSize),
		Offset:  offset,
	})
	if err != nil {
		return nil, 0, 0, fmt.Errorf("ListNotifications query: %w", err)
	}

	out := make([]*domain.Notification, 0, len(rows))
	for _, row := range rows {
		out = append(out, toDomainNotification(row))
	}

	return out, total, unreadCount, nil
}

func (r *pgNotificationRepo) MarkNotificationsRead(ctx context.Context, userID string, ids []string) (int32, error) {
	if len(ids) == 0 {
		return 0, nil
	}
	updated, err := r.q.MarkNotificationsRead(ctx, gen.MarkNotificationsReadParams{
		UserID:  userID,
		Column2: ids,
	})
	if err != nil {
		return 0, fmt.Errorf("MarkNotificationsRead: %w", err)
	}
	return int32(len(updated)), nil
}

// --- PreferenceRepo ---

type pgPreferenceRepo struct {
	q *gen.Queries
}

func NewPreferenceRepo(pool *pgxpool.Pool) PreferenceRepo {
	return &pgPreferenceRepo{q: gen.New(pool)}
}

func (r *pgPreferenceRepo) GetPreferences(ctx context.Context, userID string) (*domain.NotificationPreferences, error) {
	row, err := r.q.GetPreferences(ctx, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrPreferenceNotFound
		}
		return nil, fmt.Errorf("GetPreferences: %w", err)
	}
	return toDomainPreferences(row), nil
}

func (r *pgPreferenceRepo) UpdatePreferences(ctx context.Context, p *domain.NotificationPreferences) (*domain.NotificationPreferences, error) {
	row, err := r.q.UpsertPreferences(ctx, gen.UpsertPreferencesParams{
		UserID:       p.UserID,
		EmailEnabled: p.EmailEnabled,
		PushEnabled:  p.PushEnabled,
	})
	if err != nil {
		return nil, fmt.Errorf("UpdatePreferences: %w", err)
	}
	return toDomainPreferences(row), nil
}

// --- domain mappers ---

func toDomainNotification(r gen.Notification) *domain.Notification {
	out := &domain.Notification{
		ID:        r.ID,
		UserID:    r.UserID,
		Type:      r.Type,
		Title:     r.Title,
		Body:      r.Body,
		CreatedAt: r.CreatedAt.Time,
	}
	if r.ReadAt.Valid {
		out.ReadAt = &r.ReadAt.Time
	}
	return out
}

func toDomainPreferences(r gen.NotificationPreference) *domain.NotificationPreferences {
	return &domain.NotificationPreferences{
		ID:           r.ID,
		UserID:       r.UserID,
		EmailEnabled: r.EmailEnabled,
		PushEnabled:  r.PushEnabled,
		CreatedAt:    r.CreatedAt.Time,
	}
}
