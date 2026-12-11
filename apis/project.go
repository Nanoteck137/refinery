package apis

import (
	"context"
	"errors"
	"net/http"

	"github.com/nanoteck137/pyrin"
	"github.com/nanoteck137/refinery/app"
	"github.com/nanoteck137/refinery/database"
	"github.com/nanoteck137/refinery/service"
	"github.com/nanoteck137/refinery/tools/anvil"
	"github.com/nanoteck137/validate"
)

type ProjectData struct {
	Id   string `json:"id"`
	Slug string `json:"slug"`
	Name string `json:"name"`

	RepoOwner     string `json:"repoOwner"`
	RepoName      string `json:"repoName"`
	DefaultBranch string `json:"defaultBranch"`

	NixTarget string `json:"nixTarget"`
	Image     string `json:"image"`

	AvatarUrl *string `json:"avatarUrl"`

	RegistryId string `json:"registryId"`

	TagPattern    string `json:"tagPattern"`
	BuildTags     bool   `json:"buildTags"`
	BuildBranches bool   `json:"buildBranches"`
	PromoteLatest bool   `json:"promoteLatest"`
	Enabled       bool   `json:"enabled"`

	LastSeenTag  string `json:"lastSeenTag"`
	LastPolledAt string `json:"lastPolledAt"`

	LatestVersion string `json:"latestVersion"`
	WebhookSecret string `json:"webhookSecret"`

	Created string `json:"created"`
	Updated string `json:"updated"`
}

func ConvertDBProject(project database.Project) ProjectData {
	lastPolledAt := ""
	if project.LastPolledAt > 0 {
		lastPolledAt = formatTime(project.LastPolledAt)
	}

	var avatarUrl *string
	if project.AvatarUrl != "" {
		avatarUrl = &project.AvatarUrl
	}

	return ProjectData{
		Id:   project.Id,
		Slug: project.Slug,
		Name: project.Name,

		RepoOwner:     project.RepoOwner,
		RepoName:      project.RepoName,
		DefaultBranch: project.DefaultBranch,

		NixTarget: project.NixTarget,
		Image:     project.Image,
		AvatarUrl: avatarUrl,

		RegistryId: project.RegistryId.String,

		TagPattern:    project.TagPattern,
		BuildTags:     project.BuildTags,
		BuildBranches: project.BuildBranches,
		PromoteLatest: project.PromoteLatest,
		Enabled:       project.Enabled,

		LastSeenTag:  project.LastSeenTag,
		LastPolledAt: lastPolledAt,

		LatestVersion: project.LatestVersion,
		WebhookSecret: project.WebhookSecret,

		Created: formatTime(project.Created),
		Updated: formatTime(project.Updated),
	}
}

type GetProjects struct {
	Projects []ProjectData `json:"projects"`
}

type GetProject struct {
	Project ProjectData `json:"project"`
}

type CreateProjectBody struct {
	Name string `json:"name"`
	Slug string `json:"slug,omitempty"`

	RepoOwner     string `json:"repoOwner"`
	RepoName      string `json:"repoName"`
	DefaultBranch string `json:"defaultBranch,omitempty"`

	NixTarget string `json:"nixTarget,omitempty"`
	Image     string `json:"image"`

	RegistryId string `json:"registryId,omitempty"`

	TagPattern    string `json:"tagPattern,omitempty"`
	BuildTags     *bool  `json:"buildTags,omitempty"`
	BuildBranches *bool  `json:"buildBranches,omitempty"`
	PromoteLatest *bool  `json:"promoteLatest,omitempty"`
	Enabled       *bool  `json:"enabled,omitempty"`
}

func (b *CreateProjectBody) Transform() {
	b.Name = anvil.String(b.Name)
	b.Slug = anvil.String(b.Slug)

	b.RepoOwner = anvil.String(b.RepoOwner)
	b.RepoName = anvil.String(b.RepoName)
	b.DefaultBranch = anvil.String(b.DefaultBranch)

	b.NixTarget = anvil.String(b.NixTarget)
	b.Image = anvil.String(b.Image)

	b.RegistryId = anvil.String(b.RegistryId)
	b.TagPattern = anvil.String(b.TagPattern)
}

func (b CreateProjectBody) Validate() error {
	return validate.ValidateStruct(&b,
		validate.Field(&b.Name, validate.Required),
		validate.Field(&b.RepoOwner, validate.Required),
		validate.Field(&b.RepoName, validate.Required),
		validate.Field(&b.Image, validate.Required),
	)
}

type UpdateProjectBody struct {
	Slug *string `json:"slug,omitempty"`
	Name *string `json:"name,omitempty"`

	RepoOwner     *string `json:"repoOwner,omitempty"`
	RepoName      *string `json:"repoName,omitempty"`
	DefaultBranch *string `json:"defaultBranch,omitempty"`

	NixTarget *string `json:"nixTarget,omitempty"`
	Image     *string `json:"image,omitempty"`

	RegistryId *string `json:"registryId,omitempty"`

	TagPattern    *string `json:"tagPattern,omitempty"`
	BuildTags     *bool   `json:"buildTags,omitempty"`
	BuildBranches *bool   `json:"buildBranches,omitempty"`
	PromoteLatest *bool   `json:"promoteLatest,omitempty"`
	Enabled       *bool   `json:"enabled,omitempty"`
}

func (b *UpdateProjectBody) Transform() {
	b.Slug = anvil.StringPtr(b.Slug)
	b.Name = anvil.StringPtr(b.Name)

	b.RepoOwner = anvil.StringPtr(b.RepoOwner)
	b.RepoName = anvil.StringPtr(b.RepoName)
	b.DefaultBranch = anvil.StringPtr(b.DefaultBranch)

	b.NixTarget = anvil.StringPtr(b.NixTarget)
	b.Image = anvil.StringPtr(b.Image)

	b.RegistryId = anvil.StringPtr(b.RegistryId)
	b.TagPattern = anvil.StringPtr(b.TagPattern)
}

func (b UpdateProjectBody) Validate() error {
	return validate.ValidateStruct(&b,
		validate.Field(&b.Slug, validate.Required.When(b.Slug != nil)),
		validate.Field(&b.Name, validate.Required.When(b.Name != nil)),
		validate.Field(&b.RepoOwner, validate.Required.When(b.RepoOwner != nil)),
		validate.Field(&b.RepoName, validate.Required.When(b.RepoName != nil)),
		validate.Field(&b.DefaultBranch,
			validate.Required.When(b.DefaultBranch != nil)),
		validate.Field(&b.NixTarget, validate.Required.When(b.NixTarget != nil)),
		validate.Field(&b.Image, validate.Required.When(b.Image != nil)),
	)
}

func handleProjectServiceErrors(err error) error {
	switch {
	case errors.Is(err, service.ErrProjectServiceNotFound):
		return ProjectNotFound()
	case errors.Is(err, service.ErrProjectServiceSlugExists):
		return ProjectSlugExists()
	case errors.Is(err, service.ErrProjectServiceInvalidSlug):
		return ProjectInvalid("Invalid project slug")
	case errors.Is(err, service.ErrProjectServiceInvalidTagPattern):
		return ProjectInvalid("Invalid tag pattern")
	case errors.Is(err, service.ErrProjectServiceRegistryNotFound):
		return RegistryNotFound()
	}

	return err
}

func boolOr(value *bool, fallback bool) bool {
	if value == nil {
		return fallback
	}

	return *value
}

// projectRepoMetadata is the repository metadata Refinery stores on a project.
// Add new fields here and apply them in the refresh handler.
type projectRepoMetadata struct {
	AvatarUrl string
}

func fetchProjectRepoMetadata(
	app *app.App,
	ctx context.Context,
	owner, repo string,
) (projectRepoMetadata, error) {
	client := app.ForgejoClient()
	if client == nil || !client.Enabled() {
		return projectRepoMetadata{}, ForgejoUnavailable(
			"Forgejo is not configured",
		)
	}

	repository, err := client.GetRepository(ctx, owner, repo)
	if err != nil {
		return projectRepoMetadata{}, ForgejoError(err)
	}

	return projectRepoMetadata{
		AvatarUrl: repository.AvatarURL,
	}, nil
}

func InstallProjectHandlers(app *app.App, group pyrin.Group) {
	group.Register(
		pyrin.ApiHandler{
			Name:         "GetProjects",
			Method:       http.MethodGet,
			Path:         "/projects",
			ResponseType: GetProjects{},
			HandlerFunc: func(c pyrin.Context) (any, error) {
				_, err := User(app, c)
				if err != nil {
					return nil, err
				}

				projects, err := app.ProjectService().GetAllProjects(
					c.Request().Context(),
				)
				if err != nil {
					return nil, err
				}

				res := GetProjects{
					Projects: make([]ProjectData, len(projects)),
				}

				for i, project := range projects {
					res.Projects[i] = ConvertDBProject(project)
				}

				return res, nil
			},
		},

		pyrin.ApiHandler{
			Name:         "CreateProject",
			Method:       http.MethodPost,
			Path:         "/projects",
			ResponseType: GetProject{},
			BodyType:     CreateProjectBody{},
			HandlerFunc: func(c pyrin.Context) (any, error) {
				_, err := User(app, c, RequireAdmin)
				if err != nil {
					return nil, err
				}

				body, err := pyrin.Body[CreateProjectBody](c)
				if err != nil {
					return nil, err
				}

				ctx := c.Request().Context()

				metadata, _ := fetchProjectRepoMetadata(
					app, ctx, body.RepoOwner, body.RepoName,
				)
				avatarUrl := metadata.AvatarUrl

				project, err := app.ProjectService().CreateProject(
					ctx,
					service.CreateProjectParams{
						Slug: body.Slug,
						Name: body.Name,

						RepoOwner:     body.RepoOwner,
						RepoName:      body.RepoName,
						DefaultBranch: body.DefaultBranch,

						NixTarget: body.NixTarget,
						Image:     body.Image,
						AvatarUrl: &avatarUrl,

						RegistryId: &body.RegistryId,

						TagPattern:    body.TagPattern,
						BuildTags:     boolOr(body.BuildTags, true),
						BuildBranches: boolOr(body.BuildBranches, false),
						PromoteLatest: boolOr(body.PromoteLatest, false),
						Enabled:       boolOr(body.Enabled, true),
					},
				)
				if err != nil {
					return nil, handleProjectServiceErrors(err)
				}

				service.EmitDataChanged(
					app.Broker(),
					service.DataScopeProjects,
					project.Id,
					"created",
				)

				return GetProject{Project: ConvertDBProject(project)}, nil
			},
		},

		pyrin.ApiHandler{
			Name:         "GetProject",
			Method:       http.MethodGet,
			Path:         "/projects/:projectId",
			ResponseType: GetProject{},
			HandlerFunc: func(c pyrin.Context) (any, error) {
				_, err := User(app, c)
				if err != nil {
					return nil, err
				}

				project, err := app.ProjectService().GetProject(
					c.Request().Context(),
					service.GetProjectParams{
						ProjectId: c.Param("projectId"),
					},
				)
				if err != nil {
					return nil, handleProjectServiceErrors(err)
				}

				return GetProject{Project: ConvertDBProject(project)}, nil
			},
		},

		pyrin.ApiHandler{
			Name:         "UpdateProject",
			Method:       http.MethodPatch,
			Path:         "/projects/:projectId",
			ResponseType: GetProject{},
			BodyType:     UpdateProjectBody{},
			HandlerFunc: func(c pyrin.Context) (any, error) {
				_, err := User(app, c, RequireAdmin)
				if err != nil {
					return nil, err
				}

				body, err := pyrin.Body[UpdateProjectBody](c)
				if err != nil {
					return nil, err
				}

				ctx := c.Request().Context()

				current, err := app.ProjectService().GetProject(
					ctx,
					service.GetProjectParams{
						ProjectId: c.Param("projectId"),
					},
				)
				if err != nil {
					return nil, handleProjectServiceErrors(err)
				}

				owner := current.RepoOwner
				if body.RepoOwner != nil {
					owner = *body.RepoOwner
				}

				repoName := current.RepoName
				if body.RepoName != nil {
					repoName = *body.RepoName
				}

				var avatarUrl *string
				if metadata, metadataErr := fetchProjectRepoMetadata(
					app, ctx, owner, repoName,
				); metadataErr == nil {
					avatarUrl = &metadata.AvatarUrl
				}

				project, err := app.ProjectService().UpdateProject(
					ctx,
					service.UpdateProjectParams{
						ProjectId: current.Id,

						Slug: body.Slug,
						Name: body.Name,

						RepoOwner:     body.RepoOwner,
						RepoName:      body.RepoName,
						DefaultBranch: body.DefaultBranch,

						NixTarget: body.NixTarget,
						Image:     body.Image,
						AvatarUrl: avatarUrl,

						RegistryId: body.RegistryId,

						TagPattern:    body.TagPattern,
						BuildTags:     body.BuildTags,
						BuildBranches: body.BuildBranches,
						PromoteLatest: body.PromoteLatest,
						Enabled:       body.Enabled,
					},
				)
				if err != nil {
					return nil, handleProjectServiceErrors(err)
				}

				service.EmitDataChanged(
					app.Broker(),
					service.DataScopeProjects,
					project.Id,
					"updated",
				)

				return GetProject{Project: ConvertDBProject(project)}, nil
			},
		},

		pyrin.ApiHandler{
			Name:         "RefreshProjectMetadata",
			Method:       http.MethodPost,
			Path:         "/projects/:projectId/refresh-metadata",
			ResponseType: GetProject{},
			HandlerFunc: func(c pyrin.Context) (any, error) {
				_, err := User(app, c, RequireAdmin)
				if err != nil {
					return nil, err
				}

				ctx := c.Request().Context()

				project, err := app.ProjectService().GetProject(
					ctx,
					service.GetProjectParams{
						ProjectId: c.Param("projectId"),
					},
				)
				if err != nil {
					return nil, handleProjectServiceErrors(err)
				}

				metadata, err := fetchProjectRepoMetadata(
					app, ctx, project.RepoOwner, project.RepoName,
				)
				if err != nil {
					return nil, err
				}

				avatarUrl := metadata.AvatarUrl

				project, err = app.ProjectService().UpdateProject(
					ctx,
					service.UpdateProjectParams{
						ProjectId: project.Id,
						AvatarUrl: &avatarUrl,
					},
				)
				if err != nil {
					return nil, handleProjectServiceErrors(err)
				}

				service.EmitDataChanged(
					app.Broker(),
					service.DataScopeProjects,
					project.Id,
					"metadata",
				)

				return GetProject{Project: ConvertDBProject(project)}, nil
			},
		},

		pyrin.ApiHandler{
			Name:         "RefreshProjectWebhookSecret",
			Method:       http.MethodPost,
			Path:         "/projects/:projectId/webhook-secret/refresh",
			ResponseType: GetProject{},
			HandlerFunc: func(c pyrin.Context) (any, error) {
				_, err := User(app, c, RequireAdmin)
				if err != nil {
					return nil, err
				}

				project, err := app.ProjectService().RefreshWebhookSecret(
					c.Request().Context(),
					c.Param("projectId"),
				)
				if err != nil {
					return nil, handleProjectServiceErrors(err)
				}

				service.EmitDataChanged(
					app.Broker(),
					service.DataScopeProjects,
					project.Id,
					"webhook-secret",
				)

				return GetProject{Project: ConvertDBProject(project)}, nil
			},
		},

		pyrin.ApiHandler{
			Name:   "DeleteProject",
			Method: http.MethodDelete,
			Path:   "/projects/:projectId",
			HandlerFunc: func(c pyrin.Context) (any, error) {
				_, err := User(app, c, RequireAdmin)
				if err != nil {
					return nil, err
				}

				err = app.ProjectService().DeleteProject(
					c.Request().Context(),
					c.Param("projectId"),
				)
				if err != nil {
					return nil, handleProjectServiceErrors(err)
				}

				service.EmitDataChanged(
					app.Broker(),
					service.DataScopeProjects,
					c.Param("projectId"),
					"deleted",
				)

				return nil, nil
			},
		},
	)
}
