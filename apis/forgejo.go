package apis

import (
	"net/http"
	"time"

	"github.com/nanoteck137/pyrin"
	"github.com/nanoteck137/refinery/app"
	"github.com/nanoteck137/refinery/forgejo"
)

type ForgejoRepositoryData struct {
	Id            int64  `json:"id"`
	Name          string `json:"name"`
	FullName      string `json:"fullName"`
	Owner         string `json:"owner"`
	Description   string `json:"description"`
	DefaultBranch string `json:"defaultBranch"`

	Private  bool `json:"private"`
	Archived bool `json:"archived"`
	Fork     bool `json:"fork"`
	Empty    bool `json:"empty"`

	HtmlUrl  string `json:"htmlUrl"`
	CloneUrl string `json:"cloneUrl"`
	SshUrl   string `json:"sshUrl"`

	// AvatarUrl is null when the repository has no custom avatar.
	AvatarUrl *string `json:"avatarUrl"`
}

type GetForgejoRepositories struct {
	Repositories []ForgejoRepositoryData `json:"repositories"`
}

type ForgejoRefData struct {
	Name      string `json:"name"`
	CommitSha string `json:"commitSha"`
	Message   string `json:"message"`
	Created   string `json:"created"`
}

type GetForgejoTags struct {
	Tags []ForgejoRefData `json:"tags"`
}

type GetForgejoBranches struct {
	Branches []ForgejoRefData `json:"branches"`
}

func ConvertForgejoRepository(repo forgejo.Repository) ForgejoRepositoryData {
	var avatarUrl *string
	if repo.AvatarURL != "" {
		avatarUrl = &repo.AvatarURL
	}

	return ForgejoRepositoryData{
		Id:            repo.Id,
		Name:          repo.Name,
		FullName:      repo.FullName,
		Owner:         repo.Owner.Login,
		Description:   repo.Description,
		DefaultBranch: repo.DefaultBranch,

		Private:  repo.Private,
		Archived: repo.Archived,
		Fork:     repo.Fork,
		Empty:    repo.Empty,

		HtmlUrl:  repo.HtmlURL,
		CloneUrl: repo.CloneURL,
		SshUrl:   repo.SSHURL,

		AvatarUrl: avatarUrl,
	}
}

func formatOptionalTime(value time.Time) string {
	if value.IsZero() {
		return ""
	}

	return value.UTC().Format(time.RFC3339)
}

func InstallForgejoHandlers(app *app.App, group pyrin.Group) {
	group.Register(
		pyrin.ApiHandler{
			Name:         "GetForgejoRepositories",
			Method:       http.MethodGet,
			Path:         "/forgejo/repositories",
			ResponseType: GetForgejoRepositories{},
			HandlerFunc: func(c pyrin.Context) (any, error) {
				_, err := User(app, c, RequireAdmin)
				if err != nil {
					return nil, err
				}

				client := app.ForgejoClient()
				if client == nil || !client.Enabled() {
					return nil, ForgejoUnavailable(
						"Forgejo is not configured",
					)
				}

				ctx := c.Request().Context()

				var repos []forgejo.Repository

				if client.HasToken() {
					repos, err = client.ListUserRepositories(ctx)
				} else {
					username := app.Config().Forgejo.Username
					if username == "" {
						return nil, ForgejoUnavailable(
							"Configure forgejo.token or forgejo.username to list repositories",
						)
					}

					repos, err = client.ListUserRepositoriesByUsername(
						ctx,
						username,
					)
				}
				if err != nil {
					return nil, ForgejoError(err)
				}

				res := GetForgejoRepositories{
					Repositories: make([]ForgejoRepositoryData, len(repos)),
				}

				for i, repo := range repos {
					res.Repositories[i] = ConvertForgejoRepository(repo)
				}

				return res, nil
			},
		},

		pyrin.ApiHandler{
			Name:         "GetForgejoTags",
			Method:       http.MethodGet,
			Path:         "/forgejo/repositories/:owner/:repo/tags",
			ResponseType: GetForgejoTags{},
			HandlerFunc: func(c pyrin.Context) (any, error) {
				_, err := User(app, c)
				if err != nil {
					return nil, err
				}

				client := app.ForgejoClient()
				if client == nil || !client.Enabled() {
					return nil, ForgejoUnavailable(
						"Forgejo is not configured",
					)
				}

				tags, err := client.ListTags(
					c.Request().Context(),
					c.Param("owner"),
					c.Param("repo"),
				)
				if err != nil {
					return nil, ForgejoError(err)
				}

				forgejo.SortTags(tags)

				res := GetForgejoTags{
					Tags: make([]ForgejoRefData, len(tags)),
				}

				for i, tag := range tags {
					res.Tags[i] = ForgejoRefData{
						Name:      tag.Name,
						CommitSha: tag.Commit.SHA(),
						Message:   tag.Commit.Message,
						Created:   formatOptionalTime(tag.Commit.Time()),
					}
				}

				return res, nil
			},
		},

		pyrin.ApiHandler{
			Name:         "GetForgejoBranches",
			Method:       http.MethodGet,
			Path:         "/forgejo/repositories/:owner/:repo/branches",
			ResponseType: GetForgejoBranches{},
			HandlerFunc: func(c pyrin.Context) (any, error) {
				_, err := User(app, c)
				if err != nil {
					return nil, err
				}

				client := app.ForgejoClient()
				if client == nil || !client.Enabled() {
					return nil, ForgejoUnavailable(
						"Forgejo is not configured",
					)
				}

				branches, err := client.ListBranches(
					c.Request().Context(),
					c.Param("owner"),
					c.Param("repo"),
				)
				if err != nil {
					return nil, ForgejoError(err)
				}

				forgejo.SortBranches(branches)

				res := GetForgejoBranches{
					Branches: make([]ForgejoRefData, len(branches)),
				}

				for i, branch := range branches {
					res.Branches[i] = ForgejoRefData{
						Name:      branch.Name,
						CommitSha: branch.Commit.SHA(),
						Message:   branch.Commit.Message,
						Created:   formatOptionalTime(branch.Commit.Time()),
					}
				}

				return res, nil
			},
		},
	)
}
