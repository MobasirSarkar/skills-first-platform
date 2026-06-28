// Package repository defines the persistence contract for the notification service.
package repository

import (
	"context"

	"github.com/skills-first/platform/services/notification-service/internal/domain"
)

// NotificationRepo is the persistence interface for notifications.
type NotificationRepo interface {
	CreateNotification(ctx context.Context, n *domain.Notification) (*domain.Notification, error)
	ListNotifications(ctx context.Context, userID string, unreadOnly bool, page, pageSize int) (notifications []*domain.Notification, total int64, unreadCount int64, err error)
	MarkNotificationsRead(ctx context.Context, userID string, ids []string) (updatedCount int32, err error)
}

// PreferenceRepo is the persistence interface for notification preferences.
type PreferenceRepo interface {
	GetPreferences(ctx context.Context, userID string) (*domain.NotificationPreferences, error)
	UpdatePreferences(ctx context.Context, p *domain.NotificationPreferences) (*domain.NotificationPreferences, error)
}
