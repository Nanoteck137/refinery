package database

import (
	"context"
	"time"

	"github.com/doug-martin/goqu/v9"
)

var (
	createRegistryId = createIdGenerator(16)

	registriesTbl = goqu.T("registries")
)

type Registry struct {
	Id       string `db:"id"`
	Name     string `db:"name"`
	BasePath string `db:"base_path"`

	Username string `db:"username"`
	Password string `db:"password"`

	Created int64 `db:"created"`
	Updated int64 `db:"updated"`
}

func RegistryQuery() *goqu.SelectDataset {
	return dialect.From(registriesTbl).
		Select(
			registriesTbl.Col("id"),
			registriesTbl.Col("name"),
			registriesTbl.Col("base_path"),
			registriesTbl.Col("username"),
			registriesTbl.Col("password"),
			registriesTbl.Col("created"),
			registriesTbl.Col("updated"),
		)
}

type CreateRegistryParams struct {
	Id string

	Name     string
	BasePath string

	Username string
	Password string
}

func (db DB) CreateRegistry(
	ctx context.Context,
	params CreateRegistryParams,
) (string, error) {
	t := time.Now().UnixMilli()

	if params.Id == "" {
		params.Id = createRegistryId()
	}

	query := dialect.Insert(registriesTbl).
		Rows(goqu.Record{
			"id":        params.Id,
			"name":      params.Name,
			"base_path": params.BasePath,
			"username":  params.Username,
			"password":  params.Password,
			"created":   t,
			"updated":   t,
		})

	_, err := db.Exec(ctx, query)
	if err != nil {
		return "", err
	}

	return params.Id, nil
}

type RegistryChanges struct {
	Name     Change[string]
	BasePath Change[string]
	Username Change[string]
	Password Change[string]
}

func (db DB) UpdateRegistry(
	ctx context.Context,
	id string,
	changes RegistryChanges,
) error {
	record := goqu.Record{}

	addToRecord(record, "name", changes.Name)
	addToRecord(record, "base_path", changes.BasePath)
	addToRecord(record, "username", changes.Username)
	addToRecord(record, "password", changes.Password)

	if len(record) == 0 {
		return nil
	}

	record["updated"] = time.Now().UnixMilli()

	query := dialect.Update(registriesTbl).
		Set(record).
		Where(registriesTbl.Col("id").Eq(id))

	_, err := db.Exec(ctx, query)
	return err
}

func (db DB) DeleteRegistry(ctx context.Context, id string) error {
	query := dialect.Delete(registriesTbl).
		Where(registriesTbl.Col("id").Eq(id))

	_, err := db.Exec(ctx, query)
	return err
}

func (db DB) GetRegistryById(
	ctx context.Context,
	id string,
) (Registry, error) {
	query := RegistryQuery().
		Where(registriesTbl.Col("id").Eq(id))

	return Single[Registry](db, ctx, query)
}

func (db DB) GetAllRegistries(ctx context.Context) ([]Registry, error) {
	query := RegistryQuery().
		Order(registriesTbl.Col("name").Asc())

	return Multiple[Registry](db, ctx, query)
}

func (db DB) CountRegistries(ctx context.Context) (int, error) {
	query := dialect.From(registriesTbl).
		Select(goqu.COUNT(goqu.Star()))

	return Single[int](db, ctx, query)
}

func (db DB) CountProjectsUsingRegistry(
	ctx context.Context,
	registryId string,
) (int, error) {
	query := dialect.From(projectsTbl).
		Select(goqu.COUNT(goqu.Star())).
		Where(projectsTbl.Col("registry_id").Eq(registryId))

	return Single[int](db, ctx, query)
}
