package forgejo

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/nanoteck137/refinery/utils"
)

const pageSize = 50

type Client struct {
	logger   *slog.Logger
	baseURL  string
	token    string
	username string
	http     *http.Client
}

func New(logger *slog.Logger, baseURL, token, username string) *Client {
	return &Client{
		logger:   logger,
		baseURL:  strings.TrimRight(baseURL, "/"),
		token:    token,
		username: strings.TrimSpace(username),
		http: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *Client) Enabled() bool {
	return c.baseURL != ""
}

func (c *Client) BaseURL() string {
	return c.baseURL
}

func (c *Client) HasToken() bool {
	return c.token != ""
}

// CloneURL returns an HTTPS clone URL for a repository. When a token is
// configured it is embedded as the password. Callers must treat the result as
// a secret and never write it to logs.
func (c *Client) CloneURL(owner, repo string) string {
	cloneURL := fmt.Sprintf(
		"%s/%s/%s.git",
		c.baseURL,
		url.PathEscape(owner),
		url.PathEscape(repo),
	)

	if c.token == "" {
		return cloneURL
	}

	parsed, err := url.Parse(cloneURL)
	if err != nil {
		return cloneURL
	}

	username := c.username
	if username == "" {
		username = "git"
	}

	parsed.User = url.UserPassword(username, c.token)

	return parsed.String()
}

// RepositoryURL returns the web URL for a repository.
func (c *Client) RepositoryURL(owner, repo string) string {
	return fmt.Sprintf(
		"%s/%s/%s",
		c.baseURL,
		url.PathEscape(owner),
		url.PathEscape(repo),
	)
}

type Owner struct {
	Login string `json:"login"`
}

type Repository struct {
	Id            int64  `json:"id"`
	Name          string `json:"name"`
	FullName      string `json:"full_name"`
	Description   string `json:"description"`
	DefaultBranch string `json:"default_branch"`

	Private  bool `json:"private"`
	Archived bool `json:"archived"`
	Fork     bool `json:"fork"`
	Empty    bool `json:"empty"`

	HtmlURL   string `json:"html_url"`
	CloneURL  string `json:"clone_url"`
	SSHURL    string `json:"ssh_url"`
	AvatarURL string `json:"avatar_url"`

	Owner Owner `json:"owner"`
}

type Commit struct {
	Id        string    `json:"id"`
	Sha       string    `json:"sha"`
	Message   string    `json:"message"`
	Timestamp time.Time `json:"timestamp"`
	Created   time.Time `json:"created"`
}

func (c Commit) SHA() string {
	if c.Sha != "" {
		return c.Sha
	}

	return c.Id
}

// Time returns the best available commit time. Tag responses use "created"
// while branch responses use "timestamp".
func (c Commit) Time() time.Time {
	if !c.Created.IsZero() {
		return c.Created
	}

	return c.Timestamp
}

type Tag struct {
	Name   string `json:"name"`
	Commit Commit `json:"commit"`
}

type Branch struct {
	Name   string `json:"name"`
	Commit Commit `json:"commit"`
}

// SortTags orders tags newest-first using semantic versions when possible.
func SortTags(tags []Tag) {
	sort.SliceStable(tags, func(i, j int) bool {
		a, aok := utils.ParseSemver(tags[i].Name)
		b, bok := utils.ParseSemver(tags[j].Name)

		if aok && bok {
			return utils.CompareSemver(a, b) > 0
		}
		if aok != bok {
			return aok
		}

		return tags[i].Name > tags[j].Name
	})
}

// SortBranches orders branches alphabetically.
func SortBranches(branches []Branch) {
	sort.SliceStable(branches, func(i, j int) bool {
		return branches[i].Name < branches[j].Name
	})
}

func (c *Client) do(
	ctx context.Context,
	path string,
	query url.Values,
	out any,
) error {
	if !c.Enabled() {
		return fmt.Errorf("forgejo: base_url is not configured")
	}

	requestURL := c.baseURL + path
	if len(query) > 0 {
		requestURL += "?" + query.Encode()
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)
	if err != nil {
		return fmt.Errorf("forgejo: create request: %w", err)
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "refinery")

	if c.token != "" {
		req.Header.Set("Authorization", "token "+c.token)
	}

	res, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("forgejo: request %s: %w", path, err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(res.Body, 512))
		return fmt.Errorf(
			"forgejo: %s returned %d: %s",
			path,
			res.StatusCode,
			strings.TrimSpace(string(body)),
		)
	}

	err = json.NewDecoder(res.Body).Decode(out)
	if err != nil {
		return fmt.Errorf("forgejo: decode %s: %w", path, err)
	}

	return nil
}

func (c *Client) listRepositories(
	ctx context.Context,
	path string,
) ([]Repository, error) {
	var res []Repository

	for page := 1; page <= 40; page++ {
		var batch []Repository

		err := c.do(ctx, path, url.Values{
			"page":  []string{fmt.Sprintf("%d", page)},
			"limit": []string{fmt.Sprintf("%d", pageSize)},
		}, &batch)
		if err != nil {
			return nil, err
		}

		res = append(res, batch...)

		if len(batch) < pageSize {
			break
		}
	}

	return res, nil
}

// ListUserRepositories lists every repository visible to the configured token.
func (c *Client) ListUserRepositories(
	ctx context.Context,
) ([]Repository, error) {
	if !c.HasToken() {
		return nil, fmt.Errorf(
			"forgejo: token is required to list repositories",
		)
	}

	return c.listRepositories(ctx, "/api/v1/user/repos")
}

// ListUserRepositoriesByUsername lists the public repositories of a user. It
// is used as a fallback when no token is configured.
func (c *Client) ListUserRepositoriesByUsername(
	ctx context.Context,
	username string,
) ([]Repository, error) {
	username = strings.TrimSpace(username)
	if username == "" {
		return nil, fmt.Errorf("forgejo: username is required")
	}

	return c.listRepositories(
		ctx,
		"/api/v1/users/"+url.PathEscape(username)+"/repos",
	)
}

func (c *Client) ListTags(
	ctx context.Context,
	owner, repo string,
) ([]Tag, error) {
	var res []Tag

	for page := 1; page <= 40; page++ {
		var batch []Tag

		err := c.do(
			ctx,
			fmt.Sprintf(
				"/api/v1/repos/%s/%s/tags",
				url.PathEscape(owner),
				url.PathEscape(repo),
			),
			url.Values{
				"page":  []string{fmt.Sprintf("%d", page)},
				"limit": []string{fmt.Sprintf("%d", pageSize)},
			},
			&batch,
		)
		if err != nil {
			return nil, err
		}

		res = append(res, batch...)

		if len(batch) < pageSize {
			break
		}
	}

	return res, nil
}

func (c *Client) ListBranches(
	ctx context.Context,
	owner, repo string,
) ([]Branch, error) {
	var res []Branch

	for page := 1; page <= 40; page++ {
		var batch []Branch

		err := c.do(
			ctx,
			fmt.Sprintf(
				"/api/v1/repos/%s/%s/branches",
				url.PathEscape(owner),
				url.PathEscape(repo),
			),
			url.Values{
				"page":  []string{fmt.Sprintf("%d", page)},
				"limit": []string{fmt.Sprintf("%d", pageSize)},
			},
			&batch,
		)
		if err != nil {
			return nil, err
		}

		res = append(res, batch...)

		if len(batch) < pageSize {
			break
		}
	}

	return res, nil
}

func (c *Client) GetRepository(
	ctx context.Context,
	owner, repo string,
) (Repository, error) {
	var res Repository

	err := c.do(
		ctx,
		fmt.Sprintf(
			"/api/v1/repos/%s/%s",
			url.PathEscape(owner),
			url.PathEscape(repo),
		),
		nil,
		&res,
	)
	if err != nil {
		return Repository{}, err
	}

	return res, nil
}
