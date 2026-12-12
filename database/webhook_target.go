package database

import (
	"context"
	"time"

	"github.com/doug-martin/goqu/v9"
)

var (
	createWebhookTargetId = createIdGenerator(16)

	webhookTargetsTbl        = goqu.T("webhook_targets")
	projectWebhookTargetsTbl = goqu.T("project_webhook_targets")
)

type WebhookTarget struct {
	Id   string `db:"id"`
	Name string `db:"name"`
	Url  string `db:"url"`

	Secret  string `db:"secret"`
	Enabled bool   `db:"enabled"`

	Created int64 `db:"created"`
	Updated int64 `db:"updated"`
}

func WebhookTargetQuery() *goqu.SelectDataset {
	return dialect.From(webhookTargetsTbl).
		Select(
			webhookTargetsTbl.Col("id"),
			webhookTargetsTbl.Col("name"),
			webhookTargetsTbl.Col("url"),
			webhookTargetsTbl.Col("secret"),
			webhookTargetsTbl.Col("enabled"),
			webhookTargetsTbl.Col("created"),
			webhookTargetsTbl.Col("updated"),
		)
}

type CreateWebhookTargetParams struct {
	Id string

	Name   string
	Url    string
	Secret string
}

func (db DB) CreateWebhookTarget(
	ctx context.Context,
	params CreateWebhookTargetParams,
) (string, error) {
	t := time.Now().UnixMilli()

	if params.Id == "" {
		params.Id = createWebhookTargetId()
	}

	query := dialect.Insert(webhookTargetsTbl).
		Rows(goqu.Record{
			"id":      params.Id,
			"name":    params.Name,
			"url":     params.Url,
			"secret":  params.Secret,
			"enabled": true,
			"created": t,
			"updated": t,
		})

	_, err := db.Exec(ctx, query)
	if err != nil {
		return "", err
	}

	return params.Id, nil
}

type WebhookTargetChanges struct {
	Name    Change[string]
	Url     Change[string]
	Secret  Change[string]
	Enabled Change[bool]
}

func (db DB) UpdateWebhookTarget(
	ctx context.Context,
	id string,
	changes WebhookTargetChanges,
) error {
	record := goqu.Record{}

	addToRecord(record, "name", changes.Name)
	addToRecord(record, "url", changes.Url)
	addToRecord(record, "secret", changes.Secret)
	addToRecord(record, "enabled", changes.Enabled)

	if len(record) == 0 {
		return nil
	}

	record["updated"] = time.Now().UnixMilli()

	query := dialect.Update(webhookTargetsTbl).
		Set(record).
		Where(webhookTargetsTbl.Col("id").Eq(id))

	_, err := db.Exec(ctx, query)
	return err
}

func (db DB) DeleteWebhookTarget(ctx context.Context, id string) error {
	query := dialect.Delete(webhookTargetsTbl).
		Where(webhookTargetsTbl.Col("id").Eq(id))

	_, err := db.Exec(ctx, query)
	return err
}

func (db DB) GetWebhookTargetById(
	ctx context.Context,
	id string,
) (WebhookTarget, error) {
	query := WebhookTargetQuery().
		Where(webhookTargetsTbl.Col("id").Eq(id))

	return Single[WebhookTarget](db, ctx, query)
}

func (db DB) GetAllWebhookTargets(ctx context.Context) ([]WebhookTarget, error) {
	query := WebhookTargetQuery().
		Order(webhookTargetsTbl.Col("name").Asc())

	return Multiple[WebhookTarget](db, ctx, query)
}

func (db DB) CountWebhookTargets(ctx context.Context) (int, error) {
	query := dialect.From(webhookTargetsTbl).
		Select(goqu.COUNT(goqu.Star()))

	return Single[int](db, ctx, query)
}

func (db DB) CountProjectsUsingWebhookTarget(
	ctx context.Context,
	targetId string,
) (int, error) {
	query := dialect.From(projectWebhookTargetsTbl).
		Select(goqu.COUNT(goqu.Star())).
		Where(projectWebhookTargetsTbl.Col("target_id").Eq(targetId))

	return Single[int](db, ctx, query)
}

func (db DB) GetProjectWebhookTargetIds(
	ctx context.Context,
	projectId string,
) ([]string, error) {
	query := dialect.From(projectWebhookTargetsTbl).
		Select(projectWebhookTargetsTbl.Col("target_id")).
		Where(projectWebhookTargetsTbl.Col("project_id").Eq(projectId)).
		Order(projectWebhookTargetsTbl.Col("target_id").Asc())

	return Multiple[string](db, ctx, query)
}

func (db DB) GetWebhookTargetsForProject(
	ctx context.Context,
	projectId string,
) ([]WebhookTarget, error) {
	query := dialect.From(webhookTargetsTbl).
		InnerJoin(
			projectWebhookTargetsTbl,
			goqu.On(webhookTargetsTbl.Col("id").Eq(
				projectWebhookTargetsTbl.Col("target_id"),
			)),
		).
		Select(
			webhookTargetsTbl.Col("id"),
			webhookTargetsTbl.Col("name"),
			webhookTargetsTbl.Col("url"),
			webhookTargetsTbl.Col("secret"),
			webhookTargetsTbl.Col("enabled"),
			webhookTargetsTbl.Col("created"),
			webhookTargetsTbl.Col("updated"),
		).
		Where(projectWebhookTargetsTbl.Col("project_id").Eq(projectId)).
		Order(webhookTargetsTbl.Col("name").Asc())

	return Multiple[WebhookTarget](db, ctx, query)
}

func (db DB) GetEnabledWebhookTargetsForProject(
	ctx context.Context,
	projectId string,
) ([]WebhookTarget, error) {
	targets, err := db.GetWebhookTargetsForProject(ctx, projectId)
	if err != nil {
		return nil, err
	}

	enabled := make([]WebhookTarget, 0, len(targets))
	for _, target := range targets {
		if target.Enabled {
			enabled = append(enabled, target)
		}
	}

	return enabled, nil
}

func (db *Database) SetProjectWebhookTargets(
	ctx context.Context,
	projectId string,
	targetIds []string,
) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback()
	}()

	query := dialect.Delete(projectWebhookTargetsTbl).
		Where(projectWebhookTargetsTbl.Col("project_id").Eq(projectId))

	if _, err := tx.Exec(ctx, query); err != nil {
		return err
	}

	if len(targetIds) > 0 {
		rows := make([]goqu.Record, 0, len(targetIds))
		for _, targetId := range targetIds {
			rows = append(rows, goqu.Record{
				"project_id": projectId,
				"target_id":  targetId,
			})
		}

		insert := dialect.Insert(projectWebhookTargetsTbl).Rows(rows)
		if _, err := tx.Exec(ctx, insert); err != nil {
			return err
		}
	}

	return tx.Commit()
}
