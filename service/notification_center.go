package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/nanoteck137/refinery/database"
	"github.com/nanoteck137/refinery/tools/broker"
	"github.com/nanoteck137/refinery/types"
)

type NotificationCreatedEvent struct {
	Id string `json:"id"`

	Type    string `json:"type"`
	Title   string `json:"title"`
	Message string `json:"message"`
	Data    string `json:"data"`

	ReadAt  *string `json:"readAt"`
	Created string  `json:"created"`
}

func (e NotificationCreatedEvent) GetEventType() string {
	return "notification-created"
}

type NotificationReadEvent struct {
	Id          string `json:"id"`
	ReadAt      string `json:"readAt"`
	UnreadCount int    `json:"unreadCount"`
}

func (e NotificationReadEvent) GetEventType() string {
	return "notification-read"
}

type NotificationsReadAllEvent struct {
	UnreadCount int `json:"unreadCount"`
}

func (e NotificationsReadAllEvent) GetEventType() string {
	return "notifications-read-all"
}

type NotificationParams struct {
	Type    string
	Title   string
	Message string
	Data    any

	DedupeKey string
}

type NotificationListResult struct {
	Items       []database.Notification
	Page        types.Page
	UnreadCount int
}

type NotificationCenterService struct {
	logger *slog.Logger
	db     *database.Database

	emitter broker.EventEmitter
}

func NewNotificationCenterService(
	logger *slog.Logger,
	db *database.Database,
	emitter broker.EventEmitter,
) *NotificationCenterService {
	return &NotificationCenterService{
		logger:  logger,
		db:      db,
		emitter: emitter,
	}
}

func (s *NotificationCenterService) CreateForUsers(
	ctx context.Context,
	userIds []string,
	params NotificationParams,
) (int, error) {
	if len(userIds) == 0 {
		return 0, nil
	}

	data, err := json.Marshal(params.Data)
	if err != nil {
		return 0, fmt.Errorf("marshal notification data: %w", err)
	}

	if string(data) == "null" {
		data = []byte("{}")
	}

	if params.DedupeKey == "" {
		return 0, fmt.Errorf("notification dedupe key is required")
	}

	created := 0

	for _, userId := range userIds {
		notification, inserted, err := s.db.CreateNotification(
			ctx,
			database.CreateNotificationParams{
				UserId:    userId,
				Type:      params.Type,
				Title:     params.Title,
				Message:   params.Message,
				Data:      string(data),
				DedupeKey: params.DedupeKey,
			},
		)
		if err != nil {
			return created, err
		}

		if !inserted {
			continue
		}

		created++

		if s.emitter != nil {
			s.emitter.EmitEventToUser(
				userId,
				NotificationCreatedEvent{
					Id:      notification.Id,
					Type:    notification.Type,
					Title:   notification.Title,
					Message: notification.Message,
					Data:    notification.Data,
					ReadAt:  nullInt64TimePtr(notification.ReadAt),
					Created: formatServiceTime(notification.Created),
				},
			)
		}
	}

	return created, nil
}

func (s *NotificationCenterService) CreateForAdmins(
	ctx context.Context,
	params NotificationParams,
) (int, error) {
	userIds, err := s.db.GetAdminUserIds(ctx)
	if err != nil {
		return 0, err
	}

	return s.CreateForUsers(ctx, userIds, params)
}

func (s *NotificationCenterService) GetNotifications(
	ctx context.Context,
	userId string,
	params database.NotificationListParams,
) (NotificationListResult, error) {
	notifications, page, err := s.db.GetNotifications(ctx, userId, params)
	if err != nil {
		return NotificationListResult{}, err
	}

	unreadCount, err := s.db.CountUnreadNotifications(ctx, userId)
	if err != nil {
		return NotificationListResult{}, err
	}

	return NotificationListResult{
		Items:       notifications,
		Page:        page,
		UnreadCount: unreadCount,
	}, nil
}

func (s *NotificationCenterService) MarkRead(
	ctx context.Context,
	userId, notificationId string,
) (int, error) {
	if err := s.db.MarkNotificationRead(ctx, userId, notificationId); err != nil {
		return 0, err
	}

	unreadCount, err := s.db.CountUnreadNotifications(ctx, userId)
	if err != nil {
		return 0, err
	}

	if s.emitter != nil {
		s.emitter.EmitEventToUser(
			userId,
			NotificationReadEvent{
				Id:          notificationId,
				ReadAt:      formatServiceTime(time.Now().UnixMilli()),
				UnreadCount: unreadCount,
			},
		)
	}

	return unreadCount, nil
}

func (s *NotificationCenterService) MarkAllRead(
	ctx context.Context,
	userId string,
) (int, error) {
	if err := s.db.MarkAllNotificationsRead(ctx, userId); err != nil {
		return 0, err
	}

	if s.emitter != nil {
		s.emitter.EmitEventToUser(
			userId,
			NotificationsReadAllEvent{UnreadCount: 0},
		)
	}

	return 0, nil
}

func nullInt64TimePtr(value *int64) *string {
	if value == nil || *value <= 0 {
		return nil
	}

	formatted := time.UnixMilli(*value).UTC().Format(time.RFC3339)
	return &formatted
}

func formatServiceTime(value int64) string {
	if value <= 0 {
		return ""
	}

	return time.UnixMilli(value).UTC().Format(time.RFC3339)
}
