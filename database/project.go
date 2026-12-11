package database

import (
	"context"
	"database/sql"
	"time"

	"github.com/doug-martin/goqu/v9"
)

var (
	createProjectId = createIdGenerator(16)

	projectsTbl = goqu.T("projects")
)

type Project struct {
	Id   string `db:"id"`
	Slug string `db:"slug"`
	Name string `db:"name"`

	RepoOwner     string `db:"repo_owner"`
	RepoName      string `db:"repo_name"`
	DefaultBranch string `db:"default_branch"`

	NixTarget string `db:"nix_target"`
	Image     string `db:"image"`

	AvatarUrl string `db:"avatar_url"`

	RegistryId sql.NullString `db:"registry_id"`

	TagPattern    string `db:"tag_pattern"`
	BuildTags     bool   `db:"build_tags"`
	BuildBranches bool   `db:"build_branches"`
	PromoteLatest bool   `db:"promote_latest"`
	Enabled       bool   `db:"enabled"`

	LastSeenTag  string `db:"last_seen_tag"`
	LastPolledAt int64  `db:"last_polled_at"`

	LatestVersion string `db:"latest_version"`
	WebhookSecret string `db:"webhook_secret"`

	Created int64 `db:"created"`
	Updated int64 `db:"updated"`
}

func ProjectQuery() *goqu.SelectDataset {
	return dialect.From(projectsTbl).
		Select(
			projectsTbl.Col("id"),
			projectsTbl.Col("slug"),
			projectsTbl.Col("name"),

			projectsTbl.Col("repo_owner"),
			projectsTbl.Col("repo_name"),
			projectsTbl.Col("default_branch"),

			projectsTbl.Col("nix_target"),
			projectsTbl.Col("image"),
			projectsTbl.Col("avatar_url"),

			projectsTbl.Col("registry_id"),

			projectsTbl.Col("tag_pattern"),
			projectsTbl.Col("build_tags"),
			projectsTbl.Col("build_branches"),
			projectsTbl.Col("promote_latest"),
			projectsTbl.Col("enabled"),

			projectsTbl.Col("last_seen_tag"),
			projectsTbl.Col("last_polled_at"),

			projectsTbl.Col("latest_version"),
			projectsTbl.Col("webhook_secret"),

			projectsTbl.Col("created"),
			projectsTbl.Col("updated"),
		)
}

type CreateProjectParams struct {
	Id   string
	Slug string
	Name string

	RepoOwner     string
	RepoName      string
	DefaultBranch string

	NixTarget string
	Image     string

	AvatarUrl string

	RegistryId sql.NullString

	WebhookSecret string

	TagPattern    string
	BuildTags     bool
	BuildBranches bool
	PromoteLatest bool
	Enabled       bool
}

func (db DB) CreateProject(
	ctx context.Context,
	params CreateProjectParams,
) (string, error) {
	t := time.Now().UnixMilli()

	if params.Id == "" {
		params.Id = createProjectId()
	}

	query := dialect.Insert(projectsTbl).
		Rows(goqu.Record{
			"id":   params.Id,
			"slug": params.Slug,
			"name": params.Name,

			"repo_owner":     params.RepoOwner,
			"repo_name":      params.RepoName,
			"default_branch": params.DefaultBranch,

			"nix_target": params.NixTarget,
			"image":      params.Image,
			"avatar_url": params.AvatarUrl,

			"registry_id": params.RegistryId,

			"webhook_secret": params.WebhookSecret,

			"tag_pattern":    params.TagPattern,
			"build_tags":     params.BuildTags,
			"build_branches": params.BuildBranches,
			"promote_latest": params.PromoteLatest,
			"enabled":        params.Enabled,

			"last_seen_tag":  "",
			"last_polled_at": 0,

			"latest_version": "",

			"created": t,
			"updated": t,
		})

	_, err := db.Exec(ctx, query)
	if err != nil {
		return "", err
	}

	return params.Id, nil
}

type ProjectChanges struct {
	Slug Change[string]
	Name Change[string]

	RepoOwner     Change[string]
	RepoName      Change[string]
	DefaultBranch Change[string]

	NixTarget Change[string]
	Image     Change[string]

	AvatarUrl Change[string]

	RegistryId Change[sql.NullString]

	TagPattern    Change[string]
	BuildTags     Change[bool]
	BuildBranches Change[bool]
	PromoteLatest Change[bool]
	Enabled       Change[bool]

	LastSeenTag  Change[string]
	LastPolledAt Change[int64]

	LatestVersion Change[string]
	WebhookSecret Change[string]
}

func (db DB) UpdateProject(
	ctx context.Context,
	id string,
	changes ProjectChanges,
) error {
	record := goqu.Record{}

	addToRecord(record, "slug", changes.Slug)
	addToRecord(record, "name", changes.Name)

	addToRecord(record, "repo_owner", changes.RepoOwner)
	addToRecord(record, "repo_name", changes.RepoName)
	addToRecord(record, "default_branch", changes.DefaultBranch)

	addToRecord(record, "nix_target", changes.NixTarget)
	addToRecord(record, "image", changes.Image)

	addToRecord(record, "avatar_url", changes.AvatarUrl)

	addToRecord(record, "registry_id", changes.RegistryId)

	addToRecord(record, "tag_pattern", changes.TagPattern)
	addToRecord(record, "build_tags", changes.BuildTags)
	addToRecord(record, "build_branches", changes.BuildBranches)
	addToRecord(record, "promote_latest", changes.PromoteLatest)
	addToRecord(record, "enabled", changes.Enabled)

	addToRecord(record, "last_seen_tag", changes.LastSeenTag)
	addToRecord(record, "last_polled_at", changes.LastPolledAt)

	addToRecord(record, "latest_version", changes.LatestVersion)
	addToRecord(record, "webhook_secret", changes.WebhookSecret)

	if len(record) == 0 {
		return nil
	}

	record["updated"] = time.Now().UnixMilli()

	query := dialect.Update(projectsTbl).
		Set(record).
		Where(projectsTbl.Col("id").Eq(id))

	_, err := db.Exec(ctx, query)
	return err
}

func (db DB) DeleteProject(ctx context.Context, id string) error {
	query := dialect.Delete(projectsTbl).
		Where(projectsTbl.Col("id").Eq(id))

	_, err := db.Exec(ctx, query)
	return err
}

func (db DB) GetProjectById(
	ctx context.Context,
	id string,
) (Project, error) {
	query := ProjectQuery().
		Where(projectsTbl.Col("id").Eq(id))

	return Single[Project](db, ctx, query)
}

func (db DB) GetProjectBySlug(
	ctx context.Context,
	slug string,
) (Project, error) {
	query := ProjectQuery().
		Where(projectsTbl.Col("slug").Eq(slug))

	return Single[Project](db, ctx, query)
}

func (db DB) GetAllProjects(ctx context.Context) ([]Project, error) {
	query := ProjectQuery().
		Order(projectsTbl.Col("name").Asc())

	return Multiple[Project](db, ctx, query)
}

func (db DB) GetProjectsByRepo(
	ctx context.Context,
	owner, repo string,
) ([]Project, error) {
	query := ProjectQuery().
		Where(
			projectsTbl.Col("repo_owner").Eq(owner),
			projectsTbl.Col("repo_name").Eq(repo),
		).
		Order(projectsTbl.Col("name").Asc())

	return Multiple[Project](db, ctx, query)
}

func (db DB) CountProjects(ctx context.Context) (int, error) {
	query := dialect.From(projectsTbl).
		Select(goqu.COUNT(goqu.Star()))

	return Single[int](db, ctx, query)
}
