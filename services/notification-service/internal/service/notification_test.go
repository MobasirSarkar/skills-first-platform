package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/skills-first/platform/services/notification-service/internal/domain"
	"github.com/skills-first/platform/services/notification-service/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeNotificationRepo struct {
	items  []*domain.Notification
	nextID int
}

func (f *fakeNotificationRepo) CreateNotification(_ context.Context, n *domain.Notification) (*domain.Notification, error) {
	f.nextID++
	out := *n
	out.ID = "notif-id-" + string(rune('0'+f.nextID))
	out.CreatedAt = time.Now()
	f.items = append(f.items, &out)
	return &out, nil
}

func (f *fakeNotificationRepo) ListNotifications(_ context.Context, userID string, unreadOnly bool, page, pageSize int) ([]*domain.Notification, int64, int64, error) {
	var filtered []*domain.Notification
	var unreadCount int64
	for _, item := range f.items {
		if item.UserID == userID {
			if item.ReadAt == nil {
				unreadCount++
			}
			if !unreadOnly || item.ReadAt == nil {
				filtered = append(filtered, item)
			}
		}
	}

	// Reverse to match created_at DESC
	reversed := make([]*domain.Notification, len(filtered))
	for i, item := range filtered {
		reversed[len(filtered)-1-i] = item
	}

	// Pagination
	if page < 1 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	start := (page - 1) * pageSize
	if start > len(reversed) {
		return nil, int64(len(reversed)), unreadCount, nil
	}
	end := start + pageSize
	if end > len(reversed) {
		end = len(reversed)
	}

	return reversed[start:end], int64(len(reversed)), unreadCount, nil
}

func (f *fakeNotificationRepo) MarkNotificationsRead(_ context.Context, userID string, ids []string) (int32, error) {
	idMap := make(map[string]bool)
	for _, id := range ids {
		idMap[id] = true
	}

	var count int32
	now := time.Now()
	for _, item := range f.items {
		if item.UserID == userID && idMap[item.ID] && item.ReadAt == nil {
			item.ReadAt = &now
			count++
		}
	}
	return count, nil
}

type fakePreferenceRepo struct {
	prefs map[string]*domain.NotificationPreferences
}

func (f *fakePreferenceRepo) GetPreferences(_ context.Context, userID string) (*domain.NotificationPreferences, error) {
	p, ok := f.prefs[userID]
	if !ok {
		return nil, domain.ErrPreferenceNotFound
	}
	return p, nil
}

func (f *fakePreferenceRepo) UpdatePreferences(_ context.Context, p *domain.NotificationPreferences) (*domain.NotificationPreferences, error) {
	out := *p
	if out.ID == "" {
		out.ID = "pref-id-" + p.UserID
	}
	out.CreatedAt = time.Now()
	f.prefs[p.UserID] = &out
	return &out, nil
}

func newTestSvc() (*service.NotificationService, *fakeNotificationRepo, *fakePreferenceRepo) {
	nr := &fakeNotificationRepo{}
	pr := &fakePreferenceRepo{prefs: make(map[string]*domain.NotificationPreferences)}
	svc := service.NewNotificationService(nr, pr, nil)
	return svc, nr, pr
}

func TestGetPreferences_Default(t *testing.T) {
	t.Parallel()
	svc, _, _ := newTestSvc()

	prefs, err := svc.GetPreferences(context.Background(), "user-1")
	require.NoError(t, err)
	assert.Equal(t, "user-1", prefs.UserID)
	assert.True(t, prefs.EmailEnabled)
	assert.True(t, prefs.PushEnabled)
}

func TestUpdateAndGetPreferences(t *testing.T) {
	t.Parallel()
	svc, _, _ := newTestSvc()

	updated, err := svc.UpdatePreferences(context.Background(), &domain.NotificationPreferences{
		UserID:       "user-1",
		EmailEnabled: false,
		PushEnabled:  true,
	})
	require.NoError(t, err)
	assert.False(t, updated.EmailEnabled)

	prefs, err := svc.GetPreferences(context.Background(), "user-1")
	require.NoError(t, err)
	assert.False(t, prefs.EmailEnabled)
	assert.True(t, prefs.PushEnabled)
}

func TestSendNotification(t *testing.T) {
	t.Parallel()
	svc, nr, _ := newTestSvc()

	n, err := svc.SendNotification(context.Background(), "user-1", "WELCOME", "Hello", "Welcome to the platform!")
	require.NoError(t, err)
	assert.NotEmpty(t, n.ID)
	assert.Equal(t, "user-1", n.UserID)
	assert.Equal(t, "WELCOME", n.Type)

	assert.Len(t, nr.items, 1)
}

func TestListNotifications(t *testing.T) {
	t.Parallel()
	svc, _, _ := newTestSvc()

	_, err := svc.SendNotification(context.Background(), "user-1", "WELCOME", "Hello 1", "Body 1")
	require.NoError(t, err)
	_, err = svc.SendNotification(context.Background(), "user-1", "EVAL", "Hello 2", "Body 2")
	require.NoError(t, err)
	_, err = svc.SendNotification(context.Background(), "user-2", "EVAL", "Hello User 2", "Body User 2")
	require.NoError(t, err)

	list, total, unread, err := svc.ListNotifications(context.Background(), "user-1", false, 1, 10)
	require.NoError(t, err)
	assert.Equal(t, int64(2), total)
	assert.Equal(t, int64(2), unread)
	assert.Len(t, list, 2)
	assert.Equal(t, "EVAL", list[0].Type) // DESC order
}

func TestMarkRead(t *testing.T) {
	t.Parallel()
	svc, _, _ := newTestSvc()

	n1, err := svc.SendNotification(context.Background(), "user-1", "WELCOME", "Hello 1", "Body 1")
	require.NoError(t, err)
	n2, err := svc.SendNotification(context.Background(), "user-1", "EVAL", "Hello 2", "Body 2")
	require.NoError(t, err)

	count, err := svc.MarkRead(context.Background(), "user-1", []string{n1.ID, n2.ID})
	require.NoError(t, err)
	assert.Equal(t, int32(2), count)

	list, total, unread, err := svc.ListNotifications(context.Background(), "user-1", false, 1, 10)
	require.NoError(t, err)
	assert.Equal(t, int64(2), total)
	assert.Equal(t, int64(0), unread)
	assert.NotNil(t, list[0].ReadAt)
}
