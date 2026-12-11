package database

import (
	"context"
	"time"

	"github.com/doug-martin/goqu/v9"
)

var (
	createActivityId = createIdGenerator(16)

	activityTbl = goqu.T("activity")
)

type Activity struct {
	Id string `db:"id"`

	Type    string `db:"type"`
	Title   string `db:"title"`
	Message string `db:"message"`

	Created int64 `db:"created"`
}

func ActivityQuery() *goqu.SelectDataset {
	return dialect.From(activityTbl).
		Select(
			activityTbl.Col("id"),
			activityTbl.Col("type"),
			activityTbl.Col("title"),
			activityTbl.Col("message"),
			activityTbl.Col("created"),
		)
}

type CreateActivityParams struct {
	Id string

	Type    string
	Title   string
	Message string
}

func (db DB) CreateActivity(
	ctx context.Context,
	params CreateActivityParams,
) (Activity, error) {
	if params.Id == "" {
		params.Id = createActivityId()
	}

	query := dialect.Insert(activityTbl).
		Rows(goqu.Record{
			"id":      params.Id,
			"type":    params.Type,
			"title":   params.Title,
			"message": params.Message,
			"created": time.Now().UnixMilli(),
		})

	_, err := db.Exec(ctx, query)
	if err != nil {
		return Activity{}, err
	}

	return Single[Activity](
		db,
		ctx,
		ActivityQuery().Where(activityTbl.Col("id").Eq(params.Id)),
	)
}

func (db DB) GetActivity(
	ctx context.Context,
	limit int,
) ([]Activity, error) {
	if limit <= 0 {
		limit = 100
	}

	query := ActivityQuery().
		Order(activityTbl.Col("created").Desc()).
		Limit(uint(limit))

	return Multiple[Activity](db, ctx, query)
}

func (db DB) CountActivity(ctx context.Context) (int, error) {
	query := dialect.From(activityTbl).
		Select(goqu.COUNT(goqu.Star()))

	return Single[int](db, ctx, query)
}
