// Package service contains the notification service business logic.
package service

import (
	"context"
	"errors"

	"github.com/skills-first/platform/pkg/apperr"
	"github.com/skills-first/platform/pkg/logger"
	"github.com/skills-first/platform/services/notification-service/internal/domain"
	"github.com/skills-first/platform/services/notification-service/internal/repository"
	"go.uber.org/zap"
)

// EventPublisher defines the interface for publishing notification events (currently a stub).
type EventPublisher interface{}

// NotificationService handles logic around user preferences and notification dispatch/retrieval.
type NotificationService struct {
	notifications repository.NotificationRepo
	preferences   repository.PreferenceRepo
	publisher     EventPublisher
}

// NewNotificationService constructs a new NotificationService.
func NewNotificationService(
	notifications repository.NotificationRepo,
	preferences repository.PreferenceRepo,
	publisher EventPublisher,
) *NotificationService {
	return &NotificationService{
		notifications: notifications,
		preferences:   preferences,
		publisher:     publisher,
	}
}

// SendNotification dispatches a notification to the user after evaluating their delivery preferences.
func (s *NotificationService) SendNotification(ctx context.Context, userID, nType, title, body string) (*domain.Notification, error) {
	log := logger.FromContext(ctx)

	if userID == "" || nType == "" || title == "" || body == "" {
		return nil, apperr.New(apperr.CodeInvalidArgument, "user_id, type, title, and body are required")
	}

	// 1. Fetch preferences
	prefs, err := s.GetPreferences(ctx, userID)
	if err != nil {
		return nil, err
	}

	// 2. Perform channel delivery simulation and logging
	if prefs.EmailEnabled {
		log.Info("Sending email notification",
			zap.String("user_id", userID),
			zap.String("type", nType),
			zap.String("title", title),
		)
	}

	if prefs.PushEnabled {
		log.Info("Sending push/in-app notification",
			zap.String("user_id", userID),
			zap.String("type", nType),
			zap.String("title", title),
		)
	}

	// 3. Persist the notification in the database (acting as the in-app history)
	n := &domain.Notification{
		UserID: userID,
		Type:   nType,
		Title:  title,
		Body:   body,
	}
	created, err := s.notifications.CreateNotification(ctx, n)
	if err != nil {
		return nil, apperr.Wrap(apperr.CodeInternal, "failed to persist notification", err)
	}

	return created, nil
}

// GetPreferences retrieves the notification preferences for a user, returning defaults if they don't exist yet.
func (s *NotificationService) GetPreferences(ctx context.Context, userID string) (*domain.NotificationPreferences, error) {
	if userID == "" {
		return nil, apperr.New(apperr.CodeInvalidArgument, "user_id is required")
	}

	prefs, err := s.preferences.GetPreferences(ctx, userID)
	if err != nil {
		if errors.Is(err, domain.ErrPreferenceNotFound) {
			// Return default preferences (both email and push enabled)
			return &domain.NotificationPreferences{
				UserID:       userID,
				EmailEnabled: true,
				PushEnabled:  true,
			}, nil
		}
		return nil, apperr.Wrap(apperr.CodeInternal, "failed to fetch preferences", err)
	}

	return prefs, nil
}

// UpdatePreferences updates the notification preferences for a user.
func (s *NotificationService) UpdatePreferences(ctx context.Context, prefs *domain.NotificationPreferences) (*domain.NotificationPreferences, error) {
	if prefs.UserID == "" {
		return nil, apperr.New(apperr.CodeInvalidArgument, "user_id is required")
	}

	updated, err := s.preferences.UpdatePreferences(ctx, prefs)
	if err != nil {
		return nil, apperr.Wrap(apperr.CodeInternal, "failed to update preferences", err)
	}

	return updated, nil
}

// ListNotifications returns a paginated list of notifications for a user.
func (s *NotificationService) ListNotifications(ctx context.Context, userID string, unreadOnly bool, page, pageSize int) ([]*domain.Notification, int64, int64, error) {
	if userID == "" {
		return nil, 0, 0, apperr.New(apperr.CodeInvalidArgument, "user_id is required")
	}

	list, total, unread, err := s.notifications.ListNotifications(ctx, userID, unreadOnly, page, pageSize)
	if err != nil {
		return nil, 0, 0, apperr.Wrap(apperr.CodeInternal, "failed to list notifications", err)
	}

	return list, total, unread, nil
}

// MarkRead marks the specified notifications as read.
func (s *NotificationService) MarkRead(ctx context.Context, userID string, ids []string) (int32, error) {
	if userID == "" {
		return 0, apperr.New(apperr.CodeInvalidArgument, "user_id is required")
	}
	if len(ids) == 0 {
		return 0, nil
	}

	count, err := s.notifications.MarkNotificationsRead(ctx, userID, ids)
	if err != nil {
		return 0, apperr.Wrap(apperr.CodeInternal, "failed to mark notifications read", err)
	}

	return count, nil
}
