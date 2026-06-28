// Package handler implements the ConnectRPC NotificationService handler.
package handler

import (
	"context"

	"connectrpc.com/connect"
	v1 "github.com/skills-first/platform/gen/proto/go/notification/v1"
	"github.com/skills-first/platform/gen/proto/go/notification/v1/notificationv1connect"
	"github.com/skills-first/platform/pkg/apperr"
	"github.com/skills-first/platform/services/notification-service/internal/domain"
	"github.com/skills-first/platform/services/notification-service/internal/service"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// Handler implements notificationv1connect.NotificationServiceHandler.
type Handler struct {
	notificationv1connect.UnimplementedNotificationServiceHandler
	svc *service.NotificationService
}

// New constructs a Handler that delegates to svc.
func New(svc *service.NotificationService) *Handler {
	return &Handler{svc: svc}
}

// SendNotification creates and dispatches a notification.
func (h *Handler) SendNotification(
	ctx context.Context,
	req *connect.Request[v1.SendNotificationRequest],
) (*connect.Response[v1.SendNotificationResponse], error) {
	msg := req.Msg
	created, err := h.svc.SendNotification(ctx, msg.GetUserId(), msg.GetType().String(), msg.GetTitle(), msg.GetBody())
	if err != nil {
		return nil, apperr.ToConnect(err)
	}

	return connect.NewResponse(&v1.SendNotificationResponse{
		NotificationId: created.ID,
	}), nil
}

// GetPreferences fetches a user's notification preferences.
func (h *Handler) GetPreferences(
	ctx context.Context,
	req *connect.Request[v1.GetPreferencesRequest],
) (*connect.Response[v1.GetPreferencesResponse], error) {
	prefs, err := h.svc.GetPreferences(ctx, req.Msg.GetUserId())
	if err != nil {
		return nil, apperr.ToConnect(err)
	}

	return connect.NewResponse(&v1.GetPreferencesResponse{
		Preferences: toProtoPreferences(prefs),
	}), nil
}

// UpdatePreferences updates a user's notification preferences.
func (h *Handler) UpdatePreferences(
	ctx context.Context,
	req *connect.Request[v1.UpdatePreferencesRequest],
) (*connect.Response[v1.UpdatePreferencesResponse], error) {
	msg := req.Msg.GetPreferences()
	if msg == nil {
		return nil, apperr.ToConnect(apperr.New(apperr.CodeInvalidArgument, "preferences are required"))
	}

	prefs := &domain.NotificationPreferences{
		UserID:       msg.GetUserId(),
		EmailEnabled: msg.GetEmailEnabled(),
		PushEnabled:  msg.GetInAppEnabled(),
	}

	updated, err := h.svc.UpdatePreferences(ctx, prefs)
	if err != nil {
		return nil, apperr.ToConnect(err)
	}

	return connect.NewResponse(&v1.UpdatePreferencesResponse{
		Preferences: toProtoPreferences(updated),
	}), nil
}

// ListNotifications paginates a user's notification history.
func (h *Handler) ListNotifications(
	ctx context.Context,
	req *connect.Request[v1.ListNotificationsRequest],
) (*connect.Response[v1.ListNotificationsResponse], error) {
	msg := req.Msg
	list, total, unread, err := h.svc.ListNotifications(ctx, msg.GetUserId(), msg.GetUnreadOnly(), int(msg.GetPage()), int(msg.GetPageSize()))
	if err != nil {
		return nil, apperr.ToConnect(err)
	}

	protoNotifications := make([]*v1.Notification, len(list))
	for i, n := range list {
		protoNotifications[i] = toProtoNotification(n)
	}

	return connect.NewResponse(&v1.ListNotificationsResponse{
		Notifications: protoNotifications,
		Total:         total,
		UnreadCount:   unread,
	}), nil
}

// MarkRead marks one or more notifications as read.
func (h *Handler) MarkRead(
	ctx context.Context,
	req *connect.Request[v1.MarkReadRequest],
) (*connect.Response[v1.MarkReadResponse], error) {
	msg := req.Msg
	count, err := h.svc.MarkRead(ctx, msg.GetUserId(), msg.GetNotificationIds())
	if err != nil {
		return nil, apperr.ToConnect(err)
	}

	return connect.NewResponse(&v1.MarkReadResponse{
		UpdatedCount: count,
	}), nil
}

// ---- mappers ----

func toProtoPreferences(p *domain.NotificationPreferences) *v1.NotificationPreferences {
	return &v1.NotificationPreferences{
		UserId:                   p.UserID,
		EmailEnabled:             p.EmailEnabled,
		InAppEnabled:             p.PushEnabled,
		EvaluationNotifications: true,
		ShortlistNotifications:   true,
	}
}

func toProtoNotification(n *domain.Notification) *v1.Notification {
	var readAt *timestamppb.Timestamp
	if n.ReadAt != nil {
		readAt = timestamppb.New(*n.ReadAt)
	}

	protoType := v1.NotificationType_NOTIFICATION_TYPE_UNSPECIFIED
	if val, ok := v1.NotificationType_value[n.Type]; ok {
		protoType = v1.NotificationType(val)
	}

	return &v1.Notification{
		Id:       n.ID,
		UserId:   n.UserID,
		Type:     protoType,
		Title:    n.Title,
		Body:     n.Body,
		Channel:  v1.NotificationChannel_NOTIFICATION_CHANNEL_IN_APP,
		SentAt:   timestamppb.New(n.CreatedAt),
		ReadAt:   readAt,
	}
}
