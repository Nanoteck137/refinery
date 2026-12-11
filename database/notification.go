package database

import (
	"context"
	"time"

	"github.com/doug-martin/goqu/v9"
	"github.com/nanoteck137/refinery/types"
)

var (
	createNotificationId = createIdGenerator(16)

	notificationsTbl = goqu.T("notifications")
)

type Notification struct {
	Id string `db:"id"`

	UserId string `db:"user_id"`

	Type    string `db:"type"`
	Title   string `db:"title"`
	Message string `db:"message"`
	Data    string `db:"data"`

	DedupeKey string `db:"dedupe_key"`

	ReadAt  *int64 `db:"read_at"`
	Created int64  `db:"created"`
	Updated int64  `db:"updated"`
}

func NotificationsQuery() *goqu.SelectDataset {
	return dialect.From(notificationsTbl).
		Select(
			notificationsTbl.Col("id"),
			notificationsTbl.Col("user_id"),
			notificationsTbl.Col("type"),
			notificationsTbl.Col("title"),
			notificationsTbl.Col("message"),
			notificationsTbl.Col("data"),
			notificationsTbl.Col("dedupe_key"),
			notificationsTbl.Col("read_at"),
			notificationsTbl.Col("created"),
			notificationsTbl.Col("updated"),
		)
}

type CreateNotificationParams struct {
	Id string

	UserId string

	Type    string
	Title   string
	Message string
	Data    string

	DedupeKey string
}

func (db DB) CreateNotification(
	ctx context.Context,
	params CreateNotificationParams,
) (Notification, bool, error) {
	t := time.Now().UnixMilli()

	if params.Id == "" {
		params.Id = createNotificationId()
	}

	if params.Data == "" {
		params.Data = "{}"
	}

	query := dialect.Insert(notificationsTbl).
		Rows(goqu.Record{
			"id":         params.Id,
			"user_id":    params.UserId,
			"type":       params.Type,
			"title":      params.Title,
			"message":    params.Message,
			"data":       params.Data,
			"dedupe_key": params.DedupeKey,
			"created":    t,
			"updated":    t,
		}).
		OnConflict(goqu.DoNothing())

	result, err := db.Exec(ctx, query)
	if err != nil {
		return Notification{}, false, err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return Notification{}, false, err
	}

	if affected == 0 {
		return Notification{}, false, nil
	}

	notification, err := db.GetNotificationById(ctx, params.UserId, params.Id)
	if err != nil {
		return Notification{}, false, err
	}

	return notification, true, nil
}

func (db DB) GetNotificationById(
	ctx context.Context,
	userId, notificationId string,
) (Notification, error) {
	query := NotificationsQuery().
		Where(
			notificationsTbl.Col("id").Eq(notificationId),
			notificationsTbl.Col("user_id").Eq(userId),
		)

	return Single[Notification](db, ctx, query)
}

type NotificationListParams struct {
	UnreadOnly bool

	Page types.PageParams
}

func (db DB) GetNotifications(
	ctx context.Context,
	userId string,
	params NotificationListParams,
) ([]Notification, types.Page, error) {
	query := NotificationsQuery().
		Where(notificationsTbl.Col("user_id").Eq(userId))

	if params.UnreadOnly {
		query = query.Where(notificationsTbl.Col("read_at").IsNull())
	}

	query = query.Order(notificationsTbl.Col("created").Desc())

	page, err := buildPage(
		ctx,
		db,
		params.Page,
		query,
		notificationsTbl.Col("id"),
	)
	if err != nil {
		return nil, types.Page{}, err
	}

	query = applyPageParams(params.Page, query)

	notifications, err := Multiple[Notification](db, ctx, query)
	if err != nil {
		return nil, types.Page{}, err
	}

	return notifications, page, nil
}

func (db DB) CountUnreadNotifications(
	ctx context.Context,
	userId string,
) (int, error) {
	query := dialect.From(notificationsTbl).
		Select(goqu.COUNT(goqu.Star()).As("count")).
		Where(
			notificationsTbl.Col("user_id").Eq(userId),
			notificationsTbl.Col("read_at").IsNull(),
		)

	return Single[int](db, ctx, query)
}

func (db DB) MarkNotificationRead(
	ctx context.Context,
	userId, notificationId string,
) error {
	t := time.Now().UnixMilli()

	query := dialect.Update(notificationsTbl).
		Set(goqu.Record{
			"read_at": t,
			"updated": t,
		}).
		Where(
			notificationsTbl.Col("id").Eq(notificationId),
			notificationsTbl.Col("user_id").Eq(userId),
			notificationsTbl.Col("read_at").IsNull(),
		)

	_, err := db.Exec(ctx, query)
	return err
}

func (db DB) MarkAllNotificationsRead(
	ctx context.Context,
	userId string,
) error {
	t := time.Now().UnixMilli()

	query := dialect.Update(notificationsTbl).
		Set(goqu.Record{
			"read_at": t,
			"updated": t,
		}).
		Where(
			notificationsTbl.Col("user_id").Eq(userId),
			notificationsTbl.Col("read_at").IsNull(),
		)

	_, err := db.Exec(ctx, query)
	return err
}
