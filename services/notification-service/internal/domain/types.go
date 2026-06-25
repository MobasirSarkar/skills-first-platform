package domain

import (
	"errors"
	"time"
)

// Notification represents a single user notification record.
type Notification struct {
	ID        string
	UserID    string
	Type      string
	Title     string
	Body      string
	ReadAt    *time.Time
	CreatedAt time.Time
}

// NotificationPreferences controls a user's notification channels.
type NotificationPreferences struct {
	ID           string
	UserID       string
	EmailEnabled bool
	PushEnabled  bool // Maps to database `push_enabled` and proto `in_app_enabled`
	CreatedAt    time.Time
}

// Domain errors.
var (
	ErrNotificationNotFound = errors.New("notification not found")
	ErrPreferenceNotFound   = errors.New("preference not found")
)
