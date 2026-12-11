package service

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"log/slog"
	"regexp"
	"strings"

	"github.com/gosimple/slug"
	"github.com/nanoteck137/refinery/database"
)

var projectErr = NewServiceErrCreator("project")

var (
	ErrProjectServiceNotFound          = projectErr.New("project not found")
	ErrProjectServiceSlugExists        = projectErr.New("project slug already exists")
	ErrProjectServiceInvalidSlug       = projectErr.New("invalid project slug")
	ErrProjectServiceInvalidTagPattern = projectErr.New("invalid tag pattern")
	ErrProjectServiceRegistryNotFound  = projectErr.New("registry not found")
)

type ProjectService struct {
	logger *slog.Logger

	db *database.Database
}

func NewProjectService(
	logger *slog.Logger,
	db *database.Database,
) *ProjectService {
	return &ProjectService{
		logger: logger,
		db:     db,
	}
}

func (s *ProjectService) GetAllProjects(
	ctx context.Context,
) ([]database.Project, error) {
	projects, err := s.db.GetAllProjects(ctx)
	if err != nil {
		return nil, projectErr.Wrap("get all projects", err)
	}

	return projects, nil
}

type GetProjectParams struct {
	ProjectId string
}

func (s *ProjectService) GetProject(
	ctx context.Context,
	params GetProjectParams,
) (database.Project, error) {
	project, err := s.db.GetProjectById(ctx, params.ProjectId)
	if err != nil {
		if errors.Is(err, database.ErrItemNotFound) {
			return database.Project{}, ErrProjectServiceNotFound
		}

		return database.Project{}, projectErr.Wrap("get project", err)
	}

	return project, nil
}

type CreateProjectParams struct {
	Slug string
	Name string

	RepoOwner     string
	RepoName      string
	DefaultBranch string

	NixTarget string
	Image     string

	AvatarUrl *string

	RegistryId *string

	TagPattern    string
	BuildTags     bool
	BuildBranches bool
	PromoteLatest bool
	Enabled       bool
}

func normalizeProjectSlug(value string) string {
	return slug.Make(strings.TrimSpace(value))
}

func validateTagPattern(pattern string) error {
	if strings.TrimSpace(pattern) == "" {
		return nil
	}

	_, err := regexp.Compile(pattern)
	if err != nil {
		return ErrProjectServiceInvalidTagPattern
	}

	return nil
}

func (s *ProjectService) resolveRegistryId(
	ctx context.Context,
	value *string,
) (sql.NullString, error) {
	if value == nil {
		return sql.NullString{}, nil
	}

	id := strings.TrimSpace(*value)
	if id == "" {
		return sql.NullString{}, nil
	}

	_, err := s.db.GetRegistryById(ctx, id)
	if err != nil {
		if errors.Is(err, database.ErrItemNotFound) {
			return sql.NullString{}, ErrProjectServiceRegistryNotFound
		}

		return sql.NullString{}, projectErr.Wrap("get registry", err)
	}

	return sql.NullString{String: id, Valid: true}, nil
}

func generateWebhookSecret() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}

	return hex.EncodeToString(buf), nil
}

func (s *ProjectService) CreateProject(
	ctx context.Context,
	params CreateProjectParams,
) (database.Project, error) {
	params.Name = strings.TrimSpace(params.Name)
	params.RepoOwner = strings.TrimSpace(params.RepoOwner)
	params.RepoName = strings.TrimSpace(params.RepoName)
	params.DefaultBranch = strings.TrimSpace(params.DefaultBranch)
	params.NixTarget = strings.TrimSpace(params.NixTarget)
	params.Image = strings.TrimSpace(params.Image)
	params.TagPattern = strings.TrimSpace(params.TagPattern)

	if params.DefaultBranch == "" {
		params.DefaultBranch = "main"
	}

	if params.NixTarget == "" {
		params.NixTarget = ".#docker"
	}

	projectSlug := normalizeProjectSlug(params.Slug)
	if projectSlug == "" {
		projectSlug = normalizeProjectSlug(params.Name)
	}

	if projectSlug == "" {
		return database.Project{}, ErrProjectServiceInvalidSlug
	}

	_, err := s.db.GetProjectBySlug(ctx, projectSlug)
	if err == nil {
		return database.Project{}, ErrProjectServiceSlugExists
	}
	if !errors.Is(err, database.ErrItemNotFound) {
		return database.Project{}, projectErr.Wrap("check project slug", err)
	}

	err = validateTagPattern(params.TagPattern)
	if err != nil {
		return database.Project{}, err
	}

	registryId, err := s.resolveRegistryId(ctx, params.RegistryId)
	if err != nil {
		return database.Project{}, err
	}

	webhookSecret, err := generateWebhookSecret()
	if err != nil {
		return database.Project{}, projectErr.Wrap("generate webhook secret", err)
	}

	avatarUrl := ""
	if params.AvatarUrl != nil {
		avatarUrl = strings.TrimSpace(*params.AvatarUrl)
	}

	id, err := s.db.CreateProject(ctx, database.CreateProjectParams{
		Slug: projectSlug,
		Name: params.Name,

		RepoOwner:     params.RepoOwner,
		RepoName:      params.RepoName,
		DefaultBranch: params.DefaultBranch,

		NixTarget: params.NixTarget,
		Image:     params.Image,
		AvatarUrl: avatarUrl,

		RegistryId:    registryId,
		WebhookSecret: webhookSecret,

		TagPattern:    params.TagPattern,
		BuildTags:     params.BuildTags,
		BuildBranches: params.BuildBranches,
		PromoteLatest: params.PromoteLatest,
		Enabled:       params.Enabled,
	})
	if err != nil {
		if errors.Is(err, database.ErrItemAlreadyExists) {
			return database.Project{}, ErrProjectServiceSlugExists
		}

		return database.Project{}, projectErr.Wrap("create project", err)
	}

	return s.GetProject(ctx, GetProjectParams{ProjectId: id})
}

type UpdateProjectParams struct {
	ProjectId string

	Slug *string
	Name *string

	RepoOwner     *string
	RepoName      *string
	DefaultBranch *string

	NixTarget *string
	Image     *string

	AvatarUrl *string

	RegistryId *string

	TagPattern    *string
	BuildTags     *bool
	BuildBranches *bool
	PromoteLatest *bool
	Enabled       *bool
}

func changeFromPtr[T any](value *T) database.Change[T] {
	if value == nil {
		return database.Change[T]{}
	}

	return database.Change[T]{
		Value:   *value,
		Changed: true,
	}
}

func (s *ProjectService) UpdateProject(
	ctx context.Context,
	params UpdateProjectParams,
) (database.Project, error) {
	project, err := s.GetProject(ctx, GetProjectParams{
		ProjectId: params.ProjectId,
	})
	if err != nil {
		return database.Project{}, err
	}

	changes := database.ProjectChanges{}

	if params.Slug != nil {
		slug := normalizeProjectSlug(*params.Slug)
		if slug == "" {
			return database.Project{}, ErrProjectServiceInvalidSlug
		}

		if slug != project.Slug {
			existing, err := s.db.GetProjectBySlug(ctx, slug)
			if err == nil && existing.Id != project.Id {
				return database.Project{}, ErrProjectServiceSlugExists
			}
			if err != nil && !errors.Is(err, database.ErrItemNotFound) {
				return database.Project{}, projectErr.Wrap("check project slug", err)
			}
		}

		changes.Slug = database.Change[string]{
			Value:   slug,
			Changed: slug != project.Slug,
		}
	}

	if params.Name != nil {
		name := strings.TrimSpace(*params.Name)
		changes.Name = database.Change[string]{
			Value:   name,
			Changed: name != project.Name,
		}
	}

	changes.RepoOwner = changeFromPtr(params.RepoOwner)
	changes.RepoName = changeFromPtr(params.RepoName)
	changes.DefaultBranch = changeFromPtr(params.DefaultBranch)
	changes.NixTarget = changeFromPtr(params.NixTarget)
	changes.Image = changeFromPtr(params.Image)

	if params.AvatarUrl != nil {
		avatarUrl := strings.TrimSpace(*params.AvatarUrl)
		changes.AvatarUrl = database.Change[string]{
			Value:   avatarUrl,
			Changed: avatarUrl != project.AvatarUrl,
		}
	}

	if params.RegistryId != nil {
		registryId, err := s.resolveRegistryId(ctx, params.RegistryId)
		if err != nil {
			return database.Project{}, err
		}

		changes.RegistryId = database.Change[sql.NullString]{
			Value:   registryId,
			Changed: registryId != project.RegistryId,
		}
	}

	changes.BuildTags = changeFromPtr(params.BuildTags)
	changes.BuildBranches = changeFromPtr(params.BuildBranches)
	changes.PromoteLatest = changeFromPtr(params.PromoteLatest)
	changes.Enabled = changeFromPtr(params.Enabled)

	if params.TagPattern != nil {
		pattern := strings.TrimSpace(*params.TagPattern)

		err = validateTagPattern(pattern)
		if err != nil {
			return database.Project{}, err
		}

		changes.TagPattern = database.Change[string]{
			Value:   pattern,
			Changed: true,
		}
	}

	err = s.db.UpdateProject(ctx, project.Id, changes)
	if err != nil {
		if errors.Is(err, database.ErrItemAlreadyExists) {
			return database.Project{}, ErrProjectServiceSlugExists
		}

		return database.Project{}, projectErr.Wrap("update project", err)
	}

	return s.GetProject(ctx, GetProjectParams{ProjectId: project.Id})
}

func (s *ProjectService) RefreshWebhookSecret(
	ctx context.Context,
	projectId string,
) (database.Project, error) {
	project, err := s.GetProject(ctx, GetProjectParams{
		ProjectId: projectId,
	})
	if err != nil {
		return database.Project{}, err
	}

	secret, err := generateWebhookSecret()
	if err != nil {
		return database.Project{}, projectErr.Wrap("generate webhook secret", err)
	}

	err = s.db.UpdateProject(ctx, project.Id, database.ProjectChanges{
		WebhookSecret: database.Change[string]{
			Value:   secret,
			Changed: true,
		},
	})
	if err != nil {
		return database.Project{}, projectErr.Wrap("refresh webhook secret", err)
	}

	return s.GetProject(ctx, GetProjectParams{ProjectId: project.Id})
}

func (s *ProjectService) DeleteProject(
	ctx context.Context,
	projectId string,
) error {
	_, err := s.GetProject(ctx, GetProjectParams{ProjectId: projectId})
	if err != nil {
		return err
	}

	err = s.db.DeleteProject(ctx, projectId)
	if err != nil {
		return projectErr.Wrap("delete project", err)
	}

	return nil
}
