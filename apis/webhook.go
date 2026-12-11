package apis

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/nanoteck137/pyrin"
	"github.com/nanoteck137/refinery/app"
	"github.com/nanoteck137/refinery/database"
	"github.com/nanoteck137/refinery/service"
)

const maxWebhookBodySize = 2 << 20

type forgejoWebhookRepoOwner struct {
	Login string `json:"login"`
}

type forgejoWebhookRepository struct {
	Name     string                  `json:"name"`
	FullName string                  `json:"full_name"`
	Owner    forgejoWebhookRepoOwner `json:"owner"`
}

type forgejoWebhookPayload struct {
	Ref     string `json:"ref"`
	RefType string `json:"ref_type"`
	Before  string `json:"before"`
	After   string `json:"after"`
	Sha     string `json:"sha"`
	Deleted bool   `json:"deleted"`

	Repository forgejoWebhookRepository `json:"repository"`
}

type WebhookBuildResult struct {
	ProjectId string `json:"projectId"`
	BuildId   string `json:"buildId"`
	Ignored   bool   `json:"ignored"`
	Reason    string `json:"reason"`
}

type ForgejoWebhookResponse struct {
	Builds []WebhookBuildResult `json:"builds"`
}

func verifyForgejoSignature(secret string, body []byte, signature string) bool {
	signature = strings.TrimSpace(signature)
	signature = strings.TrimPrefix(signature, "sha256=")

	if signature == "" {
		return false
	}

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)

	expected := hex.EncodeToString(mac.Sum(nil))

	return hmac.Equal([]byte(expected), []byte(signature))
}

func isZeroSha(value string) bool {
	if value == "" {
		return false
	}

	return strings.Trim(value, "0") == ""
}

func parseWebhookRef(payload forgejoWebhookPayload) (string, string) {
	switch payload.RefType {
	case "tag":
		return database.BuildRefTag, strings.TrimSpace(payload.Ref)
	case "branch":
		return database.BuildRefBranch, strings.TrimSpace(payload.Ref)
	}

	switch {
	case strings.HasPrefix(payload.Ref, "refs/tags/"):
		return database.BuildRefTag, strings.TrimPrefix(payload.Ref, "refs/tags/")
	case strings.HasPrefix(payload.Ref, "refs/heads/"):
		return database.BuildRefBranch, strings.TrimPrefix(payload.Ref, "refs/heads/")
	default:
		return "", ""
	}
}

func splitRepoIdentity(payload forgejoWebhookPayload) (string, string) {
	owner := payload.Repository.Owner.Login
	repoName := payload.Repository.Name

	if owner == "" || repoName == "" {
		parts := strings.SplitN(payload.Repository.FullName, "/", 2)
		if len(parts) == 2 {
			if owner == "" {
				owner = parts[0]
			}
			if repoName == "" {
				repoName = parts[1]
			}
		}
	}

	return owner, repoName
}

func InstallWebhookHandlers(app *app.App, group pyrin.Group) {
	group.Register(
		pyrin.ApiHandler{
			Name:         "ForgejoWebhook",
			Method:       http.MethodPost,
			Path:         "/webhooks/forgejo",
			ResponseType: ForgejoWebhookResponse{},
			HandlerFunc: func(c pyrin.Context) (any, error) {
				request := c.Request()

				body, err := io.ReadAll(io.LimitReader(
					request.Body, maxWebhookBodySize,
				))
				if err != nil {
					return nil, err
				}

				var payload forgejoWebhookPayload
				if err := json.Unmarshal(body, &payload); err != nil {
					return nil, InvalidParam("webhook body")
				}

				refType, refName := parseWebhookRef(payload)
				if refName == "" || payload.Deleted {
					return ForgejoWebhookResponse{
						Builds: []WebhookBuildResult{},
					}, nil
				}

				commitSha := payload.After
				if commitSha == "" {
					commitSha = payload.Sha
				}
				if isZeroSha(commitSha) {
					return ForgejoWebhookResponse{
						Builds: []WebhookBuildResult{},
					}, nil
				}

				owner, repoName := splitRepoIdentity(payload)
				if owner == "" || repoName == "" {
					return nil, InvalidParam("webhook repository")
				}

				projects, err := app.DB().GetProjectsByRepo(
					request.Context(), owner, repoName,
				)
				if err != nil {
					return nil, err
				}

				res := ForgejoWebhookResponse{
					Builds: make([]WebhookBuildResult, 0, len(projects)),
				}

				signature := request.Header.Get("X-Forgejo-Signature")
				if signature == "" {
					signature = request.Header.Get("X-Gitea-Signature")
				}

				for _, project := range projects {
					result := WebhookBuildResult{
						ProjectId: project.Id,
					}

					if project.WebhookSecret == "" {
						result.Ignored = true
						result.Reason = "project has no webhook secret"
						res.Builds = append(res.Builds, result)
						continue
					}

					if !verifyForgejoSignature(
						project.WebhookSecret, body, signature,
					) {
						result.Ignored = true
						result.Reason = "invalid webhook signature"
						res.Builds = append(res.Builds, result)
						continue
					}

					if !project.Enabled {
						result.Ignored = true
						result.Reason = "project is disabled"
						res.Builds = append(res.Builds, result)
						continue
					}

					switch refType {
					case database.BuildRefTag:
						if !project.BuildTags {
							result.Ignored = true
							result.Reason = "tag builds are disabled"
							res.Builds = append(res.Builds, result)
							continue
						}

						if !service.MatchTagPattern(project.TagPattern, refName) {
							result.Ignored = true
							result.Reason = "tag does not match tag_pattern"
							res.Builds = append(res.Builds, result)
							continue
						}

					case database.BuildRefBranch:
						if !project.BuildBranches {
							result.Ignored = true
							result.Reason = "branch builds are disabled"
							res.Builds = append(res.Builds, result)
							continue
						}

						if refName != project.DefaultBranch {
							result.Ignored = true
							result.Reason = "branch is not the default branch"
							res.Builds = append(res.Builds, result)
							continue
						}
					}

					item, err := app.BuildService().CreateBuild(
						request.Context(),
						service.CreateBuildParams{
							ProjectId:   project.Id,
							TriggerType: database.BuildTriggerWebhook,
							RefType:     refType,
							RefName:     refName,
							CommitSha:   commitSha,
						},
					)
					if err != nil {
						if errors.Is(err, service.ErrBuildServiceAlreadyActive) {
							result.Ignored = true
							result.Reason = "build already active"
							res.Builds = append(res.Builds, result)
							continue
						}

						result.Ignored = true
						result.Reason = err.Error()
						res.Builds = append(res.Builds, result)
						continue
					}

					result.BuildId = item.Id
					res.Builds = append(res.Builds, result)
				}

				return res, nil
			},
		},
	)
}
