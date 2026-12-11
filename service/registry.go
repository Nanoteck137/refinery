package service

import (
	"context"
	"errors"
	"log/slog"
	"strings"

	"github.com/nanoteck137/refinery/database"
)

var registryErr = NewServiceErrCreator("registry")

var (
	ErrRegistryNotFound      = registryErr.New("registry not found")
	ErrRegistryAlreadyExists = registryErr.New("registry already exists")
	ErrRegistryInUse         = registryErr.New("registry is in use by projects")
	ErrRegistryInvalid       = registryErr.New("invalid registry")
)

type RegistryService struct {
	logger *slog.Logger

	db *database.Database
}

func NewRegistryService(
	logger *slog.Logger,
	db *database.Database,
) *RegistryService {
	return &RegistryService{
		logger: logger,
		db:     db,
	}
}

func normalizeRegistryBasePath(value string) string {
	value = strings.TrimSpace(value)
	value = strings.TrimPrefix(value, "https://")
	value = strings.TrimPrefix(value, "http://")
	value = strings.Trim(value, "/")

	return value
}

func (s *RegistryService) GetAll(
	ctx context.Context,
) ([]database.Registry, error) {
	registries, err := s.db.GetAllRegistries(ctx)
	if err != nil {
		return nil, registryErr.Wrap("get all registries", err)
	}

	return registries, nil
}

type GetRegistryParams struct {
	RegistryId string
}

func (s *RegistryService) Get(
	ctx context.Context,
	params GetRegistryParams,
) (database.Registry, error) {
	registry, err := s.db.GetRegistryById(ctx, params.RegistryId)
	if err != nil {
		if errors.Is(err, database.ErrItemNotFound) {
			return database.Registry{}, ErrRegistryNotFound
		}

		return database.Registry{}, registryErr.Wrap("get registry", err)
	}

	return registry, nil
}

type CreateRegistryParams struct {
	Name     string
	BasePath string

	Username string
	Password string
}

func (s *RegistryService) Create(
	ctx context.Context,
	params CreateRegistryParams,
) (database.Registry, error) {
	params.Name = strings.TrimSpace(params.Name)
	params.BasePath = normalizeRegistryBasePath(params.BasePath)
	params.Username = strings.TrimSpace(params.Username)

	if params.Name == "" || params.BasePath == "" {
		return database.Registry{}, ErrRegistryInvalid
	}

	id, err := s.db.CreateRegistry(ctx, database.CreateRegistryParams{
		Name:     params.Name,
		BasePath: params.BasePath,
		Username: params.Username,
		Password: params.Password,
	})
	if err != nil {
		if errors.Is(err, database.ErrItemAlreadyExists) {
			return database.Registry{}, ErrRegistryAlreadyExists
		}

		return database.Registry{}, registryErr.Wrap("create registry", err)
	}

	return s.Get(ctx, GetRegistryParams{RegistryId: id})
}

type UpdateRegistryParams struct {
	RegistryId string

	Name     *string
	BasePath *string
	Username *string
	Password *string

	ClearPassword bool
}

func (s *RegistryService) Update(
	ctx context.Context,
	params UpdateRegistryParams,
) (database.Registry, error) {
	registry, err := s.Get(ctx, GetRegistryParams{
		RegistryId: params.RegistryId,
	})
	if err != nil {
		return database.Registry{}, err
	}

	changes := database.RegistryChanges{}

	if params.Name != nil {
		name := strings.TrimSpace(*params.Name)
		if name == "" {
			return database.Registry{}, ErrRegistryInvalid
		}

		changes.Name = database.Change[string]{
			Value:   name,
			Changed: name != registry.Name,
		}
	}

	if params.BasePath != nil {
		basePath := normalizeRegistryBasePath(*params.BasePath)
		if basePath == "" {
			return database.Registry{}, ErrRegistryInvalid
		}

		changes.BasePath = database.Change[string]{
			Value:   basePath,
			Changed: basePath != registry.BasePath,
		}
	}

	if params.Username != nil {
		username := strings.TrimSpace(*params.Username)
		changes.Username = database.Change[string]{
			Value:   username,
			Changed: username != registry.Username,
		}
	}

	if params.ClearPassword {
		changes.Password = database.Change[string]{
			Value:   "",
			Changed: registry.Password != "",
		}
	} else if params.Password != nil && *params.Password != "" {
		changes.Password = database.Change[string]{
			Value:   *params.Password,
			Changed: *params.Password != registry.Password,
		}
	}

	err = s.db.UpdateRegistry(ctx, registry.Id, changes)
	if err != nil {
		if errors.Is(err, database.ErrItemAlreadyExists) {
			return database.Registry{}, ErrRegistryAlreadyExists
		}

		return database.Registry{}, registryErr.Wrap("update registry", err)
	}

	return s.Get(ctx, GetRegistryParams{RegistryId: registry.Id})
}

func (s *RegistryService) Delete(
	ctx context.Context,
	registryId string,
) error {
	_, err := s.Get(ctx, GetRegistryParams{RegistryId: registryId})
	if err != nil {
		return err
	}

	count, err := s.db.CountProjectsUsingRegistry(ctx, registryId)
	if err != nil {
		return registryErr.Wrap("count projects for registry", err)
	}

	if count > 0 {
		return ErrRegistryInUse
	}

	err = s.db.DeleteRegistry(ctx, registryId)
	if err != nil {
		return registryErr.Wrap("delete registry", err)
	}

	return nil
}
