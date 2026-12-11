package apis

import (
	"errors"
	"net/http"

	"github.com/nanoteck137/pyrin"
	"github.com/nanoteck137/refinery/app"
	"github.com/nanoteck137/refinery/database"
	"github.com/nanoteck137/refinery/service"
	"github.com/nanoteck137/refinery/tools/anvil"
)

type UserData struct {
	Id string `json:"id"`

	Email       string `json:"email"`
	DisplayName string `json:"displayName"`
	Role        string `json:"role"`

	Picture string `json:"picture"`

	Created string `json:"created"`
}

func ConvertDBUser(user database.User) UserData {
	return UserData{
		Id:          user.Id,
		Email:       user.Email,
		DisplayName: user.DisplayName,
		Role:        user.Role,
		Picture:     user.Picture.String,
		Created:     formatTime(user.Created),
	}
}

type GetUser struct {
	User UserData `json:"user"`
}

type UpdateMeBody struct {
	DisplayName *string `json:"displayName,omitempty"`
	PictureUrl  *string `json:"pictureUrl,omitempty"`
}

func (b *UpdateMeBody) Transform() {
	b.DisplayName = anvil.StringPtr(b.DisplayName)
	b.PictureUrl = anvil.StringPtr(b.PictureUrl)
}

type ApiToken struct {
	Id   string `json:"id"`
	Name string `json:"name"`

	Created string `json:"created"`
	Updated string `json:"updated"`
}

type GetApiTokens struct {
	Tokens []ApiToken `json:"tokens"`
}

type CreateApiToken struct {
	Token string `json:"token"`
}

type CreateApiTokenBody struct {
	Name string `json:"name"`
}

func (b *CreateApiTokenBody) Transform() {
	b.Name = anvil.String(b.Name)
}

func handleUserServiceErrors(err error) error {
	switch {
	case errors.Is(err, service.ErrUserServiceUserNotFound):
		return UserNotFound()
	case errors.Is(err, service.ErrUserServiceApiTokenNotFound):
		return ApiTokenNotFound()
	case errors.Is(err, service.ErrUserServiceUnauthorized):
		return NotAuthorized()
	}

	return err
}

func InstallUserHandlers(app *app.App, group pyrin.Group) {
	group.Register(
		pyrin.ApiHandler{
			Name:         "GetUser",
			Method:       http.MethodGet,
			Path:         "/users/:userId",
			ResponseType: GetUser{},
			HandlerFunc: func(c pyrin.Context) (any, error) {
				user, err := app.UserService().GetUserById(
					c.Request().Context(),
					service.GetUserByIdParams{UserId: c.Param("userId")},
				)
				if err != nil {
					return nil, handleUserServiceErrors(err)
				}

				return GetUser{User: ConvertDBUser(user)}, nil
			},
		},

		pyrin.ApiHandler{
			Name:     "UpdateMe",
			Method:   http.MethodPatch,
			Path:     "/me",
			BodyType: UpdateMeBody{},
			HandlerFunc: func(c pyrin.Context) (any, error) {
				body, err := pyrin.Body[UpdateMeBody](c)
				if err != nil {
					return nil, err
				}

				user, err := User(app, c)
				if err != nil {
					return nil, err
				}

				err = app.UserService().UpdateMe(
					c.Request().Context(),
					service.UpdateMeParams{
						UserId:      user.Id,
						DisplayName: body.DisplayName,
						PictureUrl:  body.PictureUrl,
					},
				)
				if err != nil {
					return nil, handleUserServiceErrors(err)
				}

				return nil, nil
			},
		},

		pyrin.ApiHandler{
			Name:         "GetApiTokens",
			Method:       http.MethodGet,
			Path:         "/me/apitokens",
			ResponseType: GetApiTokens{},
			HandlerFunc: func(c pyrin.Context) (any, error) {
				user, err := User(app, c)
				if err != nil {
					return nil, err
				}

				tokens, err := app.UserService().GetApiTokens(
					c.Request().Context(),
					service.GetApiTokensParams{UserId: user.Id},
				)
				if err != nil {
					return nil, handleUserServiceErrors(err)
				}

				res := GetApiTokens{
					Tokens: make([]ApiToken, len(tokens)),
				}

				for i, token := range tokens {
					res.Tokens[i] = ApiToken{
						Id:      token.Id,
						Name:    token.Name,
						Created: formatTime(token.Created),
						Updated: formatTime(token.Updated),
					}
				}

				return res, nil
			},
		},

		pyrin.ApiHandler{
			Name:         "CreateApiToken",
			Method:       http.MethodPost,
			Path:         "/me/apitokens",
			ResponseType: CreateApiToken{},
			BodyType:     CreateApiTokenBody{},
			HandlerFunc: func(c pyrin.Context) (any, error) {
				body, err := pyrin.Body[CreateApiTokenBody](c)
				if err != nil {
					return nil, err
				}

				user, err := User(app, c)
				if err != nil {
					return nil, err
				}

				tokenId, err := app.UserService().CreateApiToken(
					c.Request().Context(),
					service.CreateApiTokenParams{
						UserId: user.Id,
						Name:   body.Name,
					},
				)
				if err != nil {
					return nil, handleUserServiceErrors(err)
				}

				return CreateApiToken{Token: tokenId}, nil
			},
		},

		pyrin.ApiHandler{
			Name:   "DeleteApiToken",
			Method: http.MethodDelete,
			Path:   "/me/apitokens/:tokenId",
			HandlerFunc: func(c pyrin.Context) (any, error) {
				user, err := User(app, c)
				if err != nil {
					return nil, err
				}

				err = app.UserService().DeleteApiToken(
					c.Request().Context(),
					service.DeleteApiTokenParams{
						TokenId: c.Param("tokenId"),
						UserId:  user.Id,
					},
				)
				if err != nil {
					return nil, handleUserServiceErrors(err)
				}

				return nil, nil
			},
		},
	)
}
