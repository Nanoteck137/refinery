package database

import (
	"context"
	"time"

	"github.com/doug-martin/goqu/v9"
)

const (
	BuildStatusQueued   = "queued"
	BuildStatusRunning  = "running"
	BuildStatusSuccess  = "success"
	BuildStatusFailed   = "failed"
	BuildStatusCanceled = "canceled"
)

const (
	BuildTriggerWebhook = "webhook"
	BuildTriggerPoll    = "poll"
	BuildTriggerManual  = "manual"
	BuildTriggerRetry   = "retry"
)

const (
	BuildRefTag    = "tag"
	BuildRefBranch = "branch"
	BuildRefCommit = "commit"
)

var (
	createBuildId = createIdGenerator(16)

	buildsTbl = goqu.T("builds")
)

type Build struct {
	Id        string `db:"id"`
	ProjectId string `db:"project_id"`

	TriggerType string `db:"trigger_type"`
	RefType     string `db:"ref_type"`
	RefName     string `db:"ref_name"`
	CommitSha   string `db:"commit_sha"`
	Version     string `db:"version"`
	ImageTag    string `db:"image_tag"`

	Status string `db:"status"`
	Error  string `db:"error"`

	ImageRef       string `db:"image_ref"`
	ImageDigest    string `db:"image_digest"`
	PromotedLatest bool   `db:"promoted_latest"`

	LogPath    string `db:"log_path"`
	StartedAt  int64  `db:"started_at"`
	FinishedAt int64  `db:"finished_at"`
	Created    int64  `db:"created"`
	Updated    int64  `db:"updated"`
}

func BuildQuery() *goqu.SelectDataset {
	return dialect.From(buildsTbl).
		Select(
			buildsTbl.Col("id"),
			buildsTbl.Col("project_id"),

			buildsTbl.Col("trigger_type"),
			buildsTbl.Col("ref_type"),
			buildsTbl.Col("ref_name"),
			buildsTbl.Col("commit_sha"),
			buildsTbl.Col("version"),
			buildsTbl.Col("image_tag"),

			buildsTbl.Col("status"),
			buildsTbl.Col("error"),

			buildsTbl.Col("image_ref"),
			buildsTbl.Col("image_digest"),
			buildsTbl.Col("promoted_latest"),

			buildsTbl.Col("log_path"),
			buildsTbl.Col("started_at"),
			buildsTbl.Col("finished_at"),
			buildsTbl.Col("created"),
			buildsTbl.Col("updated"),
		)
}

type CreateBuildParams struct {
	Id        string
	ProjectId string

	TriggerType string
	RefType     string
	RefName     string
	CommitSha   string
	Version     string
	ImageTag    string
}

func (db DB) CreateBuild(
	ctx context.Context,
	params CreateBuildParams,
) (string, error) {
	t := time.Now().UnixMilli()

	if params.Id == "" {
		params.Id = createBuildId()
	}

	query := dialect.Insert(buildsTbl).
		Rows(goqu.Record{
			"id":         params.Id,
			"project_id": params.ProjectId,

			"trigger_type": params.TriggerType,
			"ref_type":     params.RefType,
			"ref_name":     params.RefName,
			"commit_sha":   params.CommitSha,
			"version":      params.Version,
			"image_tag":    params.ImageTag,

			"status": BuildStatusQueued,
			"error":  "",

			"image_ref":       "",
			"image_digest":    "",
			"promoted_latest": false,

			"log_path":    "",
			"started_at":  0,
			"finished_at": 0,

			"created": t,
			"updated": t,
		})

	_, err := db.Exec(ctx, query)
	if err != nil {
		return "", err
	}

	return params.Id, nil
}

func (db DB) GetBuildById(
	ctx context.Context,
	id string,
) (Build, error) {
	query := BuildQuery().
		Where(buildsTbl.Col("id").Eq(id))

	return Single[Build](db, ctx, query)
}

func (db DB) GetBuilds(ctx context.Context, limit int) ([]Build, error) {
	if limit <= 0 {
		limit = 50
	}

	query := BuildQuery().
		Order(buildsTbl.Col("created").Desc()).
		Limit(uint(limit))

	return Multiple[Build](db, ctx, query)
}

func (db DB) GetBuildsForProject(
	ctx context.Context,
	projectId string,
	limit int,
) ([]Build, error) {
	if limit <= 0 {
		limit = 50
	}

	query := BuildQuery().
		Where(buildsTbl.Col("project_id").Eq(projectId)).
		Order(buildsTbl.Col("created").Desc()).
		Limit(uint(limit))

	return Multiple[Build](db, ctx, query)
}

func (db DB) MarkBuildRunning(
	ctx context.Context,
	id, logPath string,
) error {
	now := time.Now().UnixMilli()

	query := dialect.Update(buildsTbl).
		Set(goqu.Record{
			"status":     BuildStatusRunning,
			"error":      "",
			"log_path":   logPath,
			"started_at": now,
			"updated":    now,
		}).
		Where(buildsTbl.Col("id").Eq(id))

	_, err := db.Exec(ctx, query)
	return err
}

func (db DB) CompleteBuild(
	ctx context.Context,
	id, imageRef, imageDigest string,
	promotedLatest bool,
) error {
	now := time.Now().UnixMilli()

	query := dialect.Update(buildsTbl).
		Set(goqu.Record{
			"status":          BuildStatusSuccess,
			"error":           "",
			"image_ref":       imageRef,
			"image_digest":    imageDigest,
			"promoted_latest": promotedLatest,
			"finished_at":     now,
			"updated":         now,
		}).
		Where(buildsTbl.Col("id").Eq(id))

	_, err := db.Exec(ctx, query)
	return err
}

func (db DB) FailBuild(
	ctx context.Context,
	id, message string,
) error {
	now := time.Now().UnixMilli()

	query := dialect.Update(buildsTbl).
		Set(goqu.Record{
			"status":      BuildStatusFailed,
			"error":       message,
			"finished_at": now,
			"updated":     now,
		}).
		Where(buildsTbl.Col("id").Eq(id))

	_, err := db.Exec(ctx, query)
	return err
}

func (db DB) CancelBuild(ctx context.Context, id string) error {
	now := time.Now().UnixMilli()

	query := dialect.Update(buildsTbl).
		Set(goqu.Record{
			"status":      BuildStatusCanceled,
			"finished_at": now,
			"updated":     now,
		}).
		Where(buildsTbl.Col("id").Eq(id))

	_, err := db.Exec(ctx, query)
	return err
}

func (db DB) CountBuilds(ctx context.Context) (int, error) {
	query := dialect.From(buildsTbl).
		Select(goqu.COUNT(goqu.Star()))

	return Single[int](db, ctx, query)
}
