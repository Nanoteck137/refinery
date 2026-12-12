package apis

import (
	"errors"
	"net/http"

	"github.com/nanoteck137/pyrin"
	"github.com/nanoteck137/refinery/app"
	"github.com/nanoteck137/refinery/database"
	"github.com/nanoteck137/refinery/service"
	"github.com/nanoteck137/refinery/tools/anvil"
	"github.com/nanoteck137/validate"
)

type WebhookTargetData struct {
	Id   string `json:"id"`
	Name string `json:"name"`
	Url  string `json:"url"`

	HasSecret bool `json:"hasSecret"`
	Enabled   bool `json:"enabled"`

	Created string `json:"created"`
	Updated string `json:"updated"`
}

func ConvertDBWebhookTarget(target database.WebhookTarget) WebhookTargetData {
	return WebhookTargetData{
		Id:        target.Id,
		Name:      target.Name,
		Url:       target.Url,
		HasSecret: target.Secret != "",
		Enabled:   target.Enabled,
		Created:   formatTime(target.Created),
		Updated:   formatTime(target.Updated),
	}
}

type GetWebhookTargets struct {
	Targets []WebhookTargetData `json:"targets"`
}

type GetWebhookTarget struct {
	Target WebhookTargetData `json:"target"`
}

type CreateWebhookTargetBody struct {
	Name   string `json:"name"`
	Url    string `json:"url"`
	Secret string `json:"secret"`
}

func (b *CreateWebhookTargetBody) Transform() {
	b.Name = anvil.String(b.Name)
	b.Url = anvil.String(b.Url)
}

func (b CreateWebhookTargetBody) Validate() error {
	return validate.ValidateStruct(&b,
		validate.Field(&b.Name, validate.Required),
		validate.Field(&b.Url, validate.Required),
		validate.Field(&b.Secret, validate.Required),
	)
}

type UpdateWebhookTargetBody struct {
	Name    *string `json:"name,omitempty"`
	Url     *string `json:"url,omitempty"`
	Secret  *string `json:"secret,omitempty"`
	Enabled *bool   `json:"enabled,omitempty"`
}

func (b *UpdateWebhookTargetBody) Transform() {
	b.Name = anvil.StringPtr(b.Name)
	b.Url = anvil.StringPtr(b.Url)
}

type GetProjectWebhookTargets struct {
	TargetIds []string `json:"targetIds"`
}

type UpdateProjectWebhookTargetsBody struct {
	TargetIds []string `json:"targetIds"`
}

type TestWebhookTarget struct {
	Ok              bool     `json:"ok"`
	StatusCode      int      `json:"statusCode"`
	Message         string   `json:"message"`
	MatchedProjects []string `json:"matchedProjects,omitempty"`
}

func handleWebhookTargetServiceErrors(err error) error {
	switch {
	case errors.Is(err, service.ErrWebhookTargetNotFound):
		return WebhookTargetNotFound()
	case errors.Is(err, service.ErrWebhookTargetInUse):
		return WebhookTargetInUse()
	case errors.Is(err, service.ErrWebhookTargetInvalid):
		return WebhookTargetInvalid("Invalid webhook target")
	}

	return err
}

func InstallWebhookTargetHandlers(app *app.App, group pyrin.Group) {
	group.Register(
		pyrin.ApiHandler{
			Name:         "GetWebhookTargets",
			Method:       http.MethodGet,
			Path:         "/webhook-targets",
			ResponseType: GetWebhookTargets{},
			HandlerFunc: func(c pyrin.Context) (any, error) {
				_, err := User(app, c, RequireAdmin)
				if err != nil {
					return nil, err
				}

				targets, err := app.WebhookTargetService().GetAll(
					c.Request().Context(),
				)
				if err != nil {
					return nil, err
				}

				res := GetWebhookTargets{
					Targets: make([]WebhookTargetData, len(targets)),
				}
				for i, target := range targets {
					res.Targets[i] = ConvertDBWebhookTarget(target)
				}

				return res, nil
			},
		},

		pyrin.ApiHandler{
			Name:         "GetWebhookTarget",
			Method:       http.MethodGet,
			Path:         "/webhook-targets/:targetId",
			ResponseType: GetWebhookTarget{},
			HandlerFunc: func(c pyrin.Context) (any, error) {
				_, err := User(app, c, RequireAdmin)
				if err != nil {
					return nil, err
				}

				target, err := app.WebhookTargetService().Get(
					c.Request().Context(),
					service.GetWebhookTargetParams{
						TargetId: c.Param("targetId"),
					},
				)
				if err != nil {
					return nil, handleWebhookTargetServiceErrors(err)
				}

				return GetWebhookTarget{
					Target: ConvertDBWebhookTarget(target),
				}, nil
			},
		},

		pyrin.ApiHandler{
			Name:         "CreateWebhookTarget",
			Method:       http.MethodPost,
			Path:         "/webhook-targets",
			ResponseType: GetWebhookTarget{},
			BodyType:     CreateWebhookTargetBody{},
			HandlerFunc: func(c pyrin.Context) (any, error) {
				_, err := User(app, c, RequireAdmin)
				if err != nil {
					return nil, err
				}

				body, err := pyrin.Body[CreateWebhookTargetBody](c)
				if err != nil {
					return nil, err
				}

				target, err := app.WebhookTargetService().Create(
					c.Request().Context(),
					service.CreateWebhookTargetParams{
						Name:   body.Name,
						Url:    body.Url,
						Secret: body.Secret,
					},
				)
				if err != nil {
					return nil, handleWebhookTargetServiceErrors(err)
				}

				return GetWebhookTarget{
					Target: ConvertDBWebhookTarget(target),
				}, nil
			},
		},

		pyrin.ApiHandler{
			Name:         "UpdateWebhookTarget",
			Method:       http.MethodPatch,
			Path:         "/webhook-targets/:targetId",
			ResponseType: GetWebhookTarget{},
			BodyType:     UpdateWebhookTargetBody{},
			HandlerFunc: func(c pyrin.Context) (any, error) {
				_, err := User(app, c, RequireAdmin)
				if err != nil {
					return nil, err
				}

				body, err := pyrin.Body[UpdateWebhookTargetBody](c)
				if err != nil {
					return nil, err
				}

				target, err := app.WebhookTargetService().Update(
					c.Request().Context(),
					service.UpdateWebhookTargetParams{
						TargetId: c.Param("targetId"),
						Name:     body.Name,
						Url:      body.Url,
						Secret:   body.Secret,
						Enabled:  body.Enabled,
					},
				)
				if err != nil {
					return nil, handleWebhookTargetServiceErrors(err)
				}

				return GetWebhookTarget{
					Target: ConvertDBWebhookTarget(target),
				}, nil
			},
		},

		pyrin.ApiHandler{
			Name:         "TestWebhookTarget",
			Method:       http.MethodPost,
			Path:         "/webhook-targets/:targetId/test",
			ResponseType: TestWebhookTarget{},
			HandlerFunc: func(c pyrin.Context) (any, error) {
				_, err := User(app, c, RequireAdmin)
				if err != nil {
					return nil, err
				}

				target, err := app.WebhookTargetService().Get(
					c.Request().Context(),
					service.GetWebhookTargetParams{
						TargetId: c.Param("targetId"),
					},
				)
				if err != nil {
					return nil, handleWebhookTargetServiceErrors(err)
				}

				result := app.WebhookDeliveryService().TestTarget(
					c.Request().Context(),
					target,
				)

				return TestWebhookTarget{
					Ok:              result.Ok,
					StatusCode:      result.StatusCode,
					Message:         result.Message,
					MatchedProjects: result.MatchedProjects,
				}, nil
			},
		},

		pyrin.ApiHandler{
			Name:   "DeleteWebhookTarget",
			Method: http.MethodDelete,
			Path:   "/webhook-targets/:targetId",
			HandlerFunc: func(c pyrin.Context) (any, error) {
				_, err := User(app, c, RequireAdmin)
				if err != nil {
					return nil, err
				}

				err = app.WebhookTargetService().Delete(
					c.Request().Context(),
					c.Param("targetId"),
				)
				if err != nil {
					return nil, handleWebhookTargetServiceErrors(err)
				}

				return nil, nil
			},
		},

		pyrin.ApiHandler{
			Name:         "GetProjectWebhookTargets",
			Method:       http.MethodGet,
			Path:         "/projects/:projectId/webhook-targets",
			ResponseType: GetProjectWebhookTargets{},
			HandlerFunc: func(c pyrin.Context) (any, error) {
				_, err := User(app, c)
				if err != nil {
					return nil, err
				}

				projectId := c.Param("projectId")
				if _, err := app.ProjectService().GetProject(
					c.Request().Context(),
					service.GetProjectParams{ProjectId: projectId},
				); err != nil {
					return nil, handleProjectServiceErrors(err)
				}

				ids, err := app.WebhookTargetService().GetProjectTargetIds(
					c.Request().Context(),
					projectId,
				)
				if err != nil {
					return nil, err
				}

				return GetProjectWebhookTargets{TargetIds: ids}, nil
			},
		},

		pyrin.ApiHandler{
			Name:         "UpdateProjectWebhookTargets",
			Method:       http.MethodPut,
			Path:         "/projects/:projectId/webhook-targets",
			ResponseType: GetProjectWebhookTargets{},
			BodyType:     UpdateProjectWebhookTargetsBody{},
			HandlerFunc: func(c pyrin.Context) (any, error) {
				_, err := User(app, c, RequireAdmin)
				if err != nil {
					return nil, err
				}

				projectId := c.Param("projectId")
				if _, err := app.ProjectService().GetProject(
					c.Request().Context(),
					service.GetProjectParams{ProjectId: projectId},
				); err != nil {
					return nil, handleProjectServiceErrors(err)
				}

				body, err := pyrin.Body[UpdateProjectWebhookTargetsBody](c)
				if err != nil {
					return nil, err
				}

				err = app.WebhookTargetService().SetProjectTargets(
					c.Request().Context(),
					projectId,
					body.TargetIds,
				)
				if err != nil {
					return nil, handleWebhookTargetServiceErrors(err)
				}

				ids, err := app.WebhookTargetService().GetProjectTargetIds(
					c.Request().Context(),
					projectId,
				)
				if err != nil {
					return nil, err
				}

				return GetProjectWebhookTargets{TargetIds: ids}, nil
			},
		},
	)
}
