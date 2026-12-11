package database

import (
	"context"
	"database/sql"
	"time"

	"github.com/doug-martin/goqu/v9"
	"github.com/nanoteck137/refinery/types"
)

var (
	createUserId = createIdGenerator(10)

	usersTbl = goqu.T("users")
)

type User struct {
	Id    string `db:"id"`
	Email string `db:"email"`

	DisplayName string `db:"display_name"`
	Role        string `db:"role"`

	Picture sql.NullString `db:"picture"`

	Created int64 `db:"created"`
	Updated int64 `db:"updated"`
}

func UserQuery() *goqu.SelectDataset {
	query := dialect.From(usersTbl).
		Select(
			usersTbl.Col("id"),
			usersTbl.Col("email"),

			usersTbl.Col("display_name"),
			usersTbl.Col("role"),

			usersTbl.Col("picture"),

			usersTbl.Col("created"),
			usersTbl.Col("updated"),
		)

	return query
}

type CreateUserParams struct {
	Id    string
	Email string

	DisplayName string
	Role        string

	Picture sql.NullString

	Created int64
	Updated int64
}

func (db DB) CreateUser(
	ctx context.Context,
	params CreateUserParams,
) (string, error) {
	if params.Created == 0 && params.Updated == 0 {
		t := time.Now().UnixMilli()
		params.Created = t
		params.Updated = t
	}

	if params.Id == "" {
		params.Id = createUserId()
	}

	query := dialect.Insert(usersTbl).
		Rows(goqu.Record{
			"id":    params.Id,
			"email": params.Email,

			"display_name": params.DisplayName,
			"role":         params.Role,

			"picture": params.Picture,

			"created": params.Created,
			"updated": params.Updated,
		})

	_, err := db.Exec(ctx, query)
	if err != nil {
		return "", err
	}

	return params.Id, nil
}

type UserChanges struct {
	DisplayName Change[string]
	Role        Change[string]

	Picture Change[sql.NullString]

	Created Change[int64]
}

func (db DB) UpdateUser(
	ctx context.Context,
	id string,
	changes UserChanges,
) error {
	record := goqu.Record{}

	addToRecord(record, "display_name", changes.DisplayName)
	addToRecord(record, "role", changes.Role)

	addToRecord(record, "picture", changes.Picture)

	addToRecord(record, "created", changes.Created)

	if len(record) == 0 {
		return nil
	}

	record["updated"] = time.Now().UnixMilli()

	query := dialect.Update(usersTbl).
		Set(record).
		Where(usersTbl.Col("id").Eq(id))

	_, err := db.Exec(ctx, query)
	if err != nil {
		return err
	}

	return nil
}

func (db DB) DeleteUser(ctx context.Context, id string) error {
	query := dialect.Delete(usersTbl).
		Where(usersTbl.Col("id").Eq(id))

	_, err := db.Exec(ctx, query)
	return err
}

func (db DB) CountUsers(ctx context.Context) (int, error) {
	query := UserQuery().
		Select(
			goqu.COUNT(usersTbl.Col("id")).As("count"),
		)

	return Single[int](db, ctx, query)
}

func (db DB) GetAllUsers(ctx context.Context) ([]User, error) {
	query := UserQuery().
		Order(usersTbl.Col("display_name").Asc())

	return Multiple[User](db, ctx, query)
}

func (db DB) GetUsersIn(ctx context.Context, in any) ([]User, error) {
	query := UserQuery().
		Where(usersTbl.Col("id").In(in))

	return Multiple[User](db, ctx, query)
}

func (db DB) GetAdminUserIds(ctx context.Context) ([]string, error) {
	query := dialect.From(usersTbl).
		Select(usersTbl.Col("id")).
		Where(
			usersTbl.Col("role").In(types.RoleSuperUser, types.RoleAdmin),
		).
		Order(usersTbl.Col("created").Asc())

	return Multiple[string](db, ctx, query)
}

func (db DB) GetUserById(ctx context.Context, id string) (User, error) {
	query := UserQuery().
		Where(usersTbl.Col("id").Eq(id))

	return Single[User](db, ctx, query)
}

func (db DB) GetUserByEmail(
	ctx context.Context,
	email string,
) (User, error) {
	query := UserQuery().
		Where(usersTbl.Col("email").Eq(email))

	return Single[User](db, ctx, query)
}
