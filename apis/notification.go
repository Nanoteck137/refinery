package apis

import (
	"net/http"

	"github.com/nanoteck137/pyrin"
	"github.com/nanoteck137/refinery/app"
	"github.com/nanoteck137/refinery/database"
	"github.com/nanoteck137/refinery/types"
)

type NotificationData struct {
	Id string `json:"id"`

	Type    string `json:"type"`
	Title   string `json:"title"`
	Message string `json:"message"`
	Data    string `json:"data"`

	Read   bool    `json:"read"`
	ReadAt *string `json:"readAt"`

	Created string `json:"created"`
}

type GetNotificationsResponse struct {
	Page        types.Page         `json:"page"`
	Items       []NotificationData `json:"items"`
	UnreadCount int                `json:"unreadCount"`
}

type NotificationReadResponse struct {
	UnreadCount int `json:"unreadCount"`
}

func convertNotification(item database.Notification) NotificationData {
	data := item.Data
	if data == "" {
		data = "{}"
	}

	readAt := nullInt64TimePtr(item.ReadAt)

	return NotificationData{
		Id:      item.Id,
		Type:    item.Type,
		Title:   item.Title,
		Message: item.Message,
		Data:    data,
		Read:    readAt != nil,
		ReadAt:  readAt,
		Created: formatTime(item.Created),
	}
}

func nullInt64TimePtr(value *int64) *string {
	if value == nil || *value <= 0 {
		return nil
	}

	formatted := formatTime(*value)
	return &formatted
}

func InstallNotificationHandlers(app *app.App, group pyrin.Group) {
	group.Register(
		pyrin.ApiHandler{
			Name:         "GetNotifications",
			Method:       http.MethodGet,
			Path:         "/notifications",
			ResponseType: GetNotificationsResponse{},
			HandlerFunc: func(c pyrin.Context) (any, error) {
				user, err := User(app, c)
				if err != nil {
					return nil, err
				}

				query := c.Request().URL.Query()
				params := getPageParams(query, 20)

				result, err := app.NotificationCenterService().GetNotifications(
					c.Request().Context(),
					user.Id,
					database.NotificationListParams{
						UnreadOnly: query.Get("unread") == "true",
						Page:       params,
					},
				)
				if err != nil {
					return nil, err
				}

				items := make([]NotificationData, len(result.Items))
				for i, item := range result.Items {
					items[i] = convertNotification(item)
				}

				return GetNotificationsResponse{
					Page:        result.Page,
					Items:       items,
					UnreadCount: result.UnreadCount,
				}, nil
			},
		},

		pyrin.ApiHandler{
			Name:         "MarkNotificationRead",
			Method:       http.MethodPost,
			Path:         "/notifications/:notificationId/read",
			ResponseType: NotificationReadResponse{},
			HandlerFunc: func(c pyrin.Context) (any, error) {
				user, err := User(app, c)
				if err != nil {
					return nil, err
				}

				unreadCount, err := app.NotificationCenterService().MarkRead(
					c.Request().Context(),
					user.Id,
					c.Param("notificationId"),
				)
				if err != nil {
					return nil, err
				}

				return NotificationReadResponse{UnreadCount: unreadCount}, nil
			},
		},

		pyrin.ApiHandler{
			Name:         "MarkAllNotificationsRead",
			Method:       http.MethodPost,
			Path:         "/notifications/read-all",
			ResponseType: NotificationReadResponse{},
			HandlerFunc: func(c pyrin.Context) (any, error) {
				user, err := User(app, c)
				if err != nil {
					return nil, err
				}

				unreadCount, err := app.NotificationCenterService().MarkAllRead(
					c.Request().Context(),
					user.Id,
				)
				if err != nil {
					return nil, err
				}

				return NotificationReadResponse{UnreadCount: unreadCount}, nil
			},
		},
	)
}
