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

type RegistryData struct {
	Id       string `json:"id"`
	Name     string `json:"name"`
	BasePath string `json:"basePath"`

	Username    string `json:"username"`
	HasPassword bool   `json:"hasPassword"`

	Created string `json:"created"`
	Updated string `json:"updated"`
}

func ConvertDBRegistry(registry database.Registry) RegistryData {
	return RegistryData{
		Id:          registry.Id,
		Name:        registry.Name,
		BasePath:    registry.BasePath,
		Username:    registry.Username,
		HasPassword: registry.Password != "",
		Created:     formatTime(registry.Created),
		Updated:     formatTime(registry.Updated),
	}
}

type GetRegistries struct {
	Registries []RegistryData `json:"registries"`
}

type GetRegistry struct {
	Registry RegistryData `json:"registry"`
}

type CreateRegistryBody struct {
	Name     string `json:"name"`
	BasePath string `json:"basePath"`

	Username string `json:"username,omitempty"`
	Password string `json:"password,omitempty"`
}

func (b *CreateRegistryBody) Transform() {
	b.Name = anvil.String(b.Name)
	b.BasePath = anvil.String(b.BasePath)
	b.Username = anvil.String(b.Username)
}

func (b CreateRegistryBody) Validate() error {
	return validate.ValidateStruct(&b,
		validate.Field(&b.Name, validate.Required),
		validate.Field(&b.BasePath, validate.Required),
	)
}

type UpdateRegistryBody struct {
	Name     *string `json:"name,omitempty"`
	BasePath *string `json:"basePath,omitempty"`

	Username *string `json:"username,omitempty"`
	Password *string `json:"password,omitempty"`

	ClearPassword bool `json:"clearPassword,omitempty"`
}

func (b *UpdateRegistryBody) Transform() {
	b.Name = anvil.StringPtr(b.Name)
	b.BasePath = anvil.StringPtr(b.BasePath)
	b.Username = anvil.StringPtr(b.Username)
}

func (b UpdateRegistryBody) Validate() error {
	return validate.ValidateStruct(&b,
		validate.Field(&b.Name, validate.Required.When(b.Name != nil)),
		validate.Field(&b.BasePath, validate.Required.When(b.BasePath != nil)),
	)
}

func handleRegistryServiceErrors(err error) error {
	switch {
	case errors.Is(err, service.ErrRegistryNotFound):
		return RegistryNotFound()
	case errors.Is(err, service.ErrRegistryAlreadyExists):
		return RegistryAlreadyExists()
	case errors.Is(err, service.ErrRegistryInUse):
		return RegistryInUse()
	case errors.Is(err, service.ErrRegistryInvalid):
		return RegistryInvalid("Invalid registry")
	}

	return err
}

func InstallRegistryHandlers(app *app.App, group pyrin.Group) {
	group.Register(
		pyrin.ApiHandler{
			Name:         "GetRegistries",
			Method:       http.MethodGet,
			Path:         "/registries",
			ResponseType: GetRegistries{},
			HandlerFunc: func(c pyrin.Context) (any, error) {
				_, err := User(app, c)
				if err != nil {
					return nil, err
				}

				registries, err := app.RegistryService().GetAll(
					c.Request().Context(),
				)
				if err != nil {
					return nil, handleRegistryServiceErrors(err)
				}

				res := GetRegistries{
					Registries: make([]RegistryData, len(registries)),
				}

				for i, registry := range registries {
					res.Registries[i] = ConvertDBRegistry(registry)
				}

				return res, nil
			},
		},

		pyrin.ApiHandler{
			Name:         "CreateRegistry",
			Method:       http.MethodPost,
			Path:         "/registries",
			ResponseType: GetRegistry{},
			BodyType:     CreateRegistryBody{},
			HandlerFunc: func(c pyrin.Context) (any, error) {
				_, err := User(app, c, RequireAdmin)
				if err != nil {
					return nil, err
				}

				body, err := pyrin.Body[CreateRegistryBody](c)
				if err != nil {
					return nil, err
				}

				registry, err := app.RegistryService().Create(
					c.Request().Context(),
					service.CreateRegistryParams{
						Name:     body.Name,
						BasePath: body.BasePath,
						Username: body.Username,
						Password: body.Password,
					},
				)
				if err != nil {
					return nil, handleRegistryServiceErrors(err)
				}

				service.EmitDataChanged(
					app.Broker(),
					service.DataScopeRegistries,
					registry.Id,
					"created",
				)

				return GetRegistry{Registry: ConvertDBRegistry(registry)}, nil
			},
		},

		pyrin.ApiHandler{
			Name:         "GetRegistry",
			Method:       http.MethodGet,
			Path:         "/registries/:registryId",
			ResponseType: GetRegistry{},
			HandlerFunc: func(c pyrin.Context) (any, error) {
				_, err := User(app, c)
				if err != nil {
					return nil, err
				}

				registry, err := app.RegistryService().Get(
					c.Request().Context(),
					service.GetRegistryParams{
						RegistryId: c.Param("registryId"),
					},
				)
				if err != nil {
					return nil, handleRegistryServiceErrors(err)
				}

				return GetRegistry{Registry: ConvertDBRegistry(registry)}, nil
			},
		},

		pyrin.ApiHandler{
			Name:         "UpdateRegistry",
			Method:       http.MethodPatch,
			Path:         "/registries/:registryId",
			ResponseType: GetRegistry{},
			BodyType:     UpdateRegistryBody{},
			HandlerFunc: func(c pyrin.Context) (any, error) {
				_, err := User(app, c, RequireAdmin)
				if err != nil {
					return nil, err
				}

				body, err := pyrin.Body[UpdateRegistryBody](c)
				if err != nil {
					return nil, err
				}

				registry, err := app.RegistryService().Update(
					c.Request().Context(),
					service.UpdateRegistryParams{
						RegistryId:    c.Param("registryId"),
						Name:          body.Name,
						BasePath:      body.BasePath,
						Username:      body.Username,
						Password:      body.Password,
						ClearPassword: body.ClearPassword,
					},
				)
				if err != nil {
					return nil, handleRegistryServiceErrors(err)
				}

				service.EmitDataChanged(
					app.Broker(),
					service.DataScopeRegistries,
					registry.Id,
					"updated",
				)

				return GetRegistry{Registry: ConvertDBRegistry(registry)}, nil
			},
		},

		pyrin.ApiHandler{
			Name:   "DeleteRegistry",
			Method: http.MethodDelete,
			Path:   "/registries/:registryId",
			HandlerFunc: func(c pyrin.Context) (any, error) {
				_, err := User(app, c, RequireAdmin)
				if err != nil {
					return nil, err
				}

				registryId := c.Param("registryId")

				err = app.RegistryService().Delete(
					c.Request().Context(), registryId,
				)
				if err != nil {
					return nil, handleRegistryServiceErrors(err)
				}

				service.EmitDataChanged(
					app.Broker(),
					service.DataScopeRegistries,
					registryId,
					"deleted",
				)

				return nil, nil
			},
		},
	)
}
