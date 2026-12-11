package apis

import (
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/nanoteck137/pyrin"
	"github.com/nanoteck137/refinery/app"
	"github.com/nanoteck137/refinery/database"
	"github.com/nanoteck137/refinery/types"
)

type UserCheckFunc func(user *database.User) error

func RequireAdmin(user *database.User) error {
	if user.Role != types.RoleSuperUser && user.Role != types.RoleAdmin {
		return InvalidAuth("user requires 'super_user' or 'admin' role")
	}

	return nil
}

func User(
	app *app.App,
	c pyrin.Context,
	checks ...UserCheckFunc,
) (*database.User, error) {
	user, err := getUser(app, c)
	if err != nil {
		return nil, err
	}

	for _, check := range checks {
		err := check(user)
		if err != nil {
			return nil, err
		}
	}

	return user, nil
}

func parseAuthHeader(authHeader string) string {
	splits := strings.Split(authHeader, " ")
	if len(splits) != 2 {
		return ""
	}

	if splits[0] != "Bearer" {
		return ""
	}

	return splits[1]
}

func getUser(app *app.App, c pyrin.Context) (*database.User, error) {
	ctx := c.Request().Context()

	apiTokenHeader := c.Request().Header.Get("X-Api-Token")
	if apiTokenHeader != "" {
		token, err := app.DB().GetApiTokenById(ctx, apiTokenHeader)
		if err != nil {
			if errors.Is(err, database.ErrItemNotFound) {
				return nil, InvalidAuth("invalid api token")
			}

			return nil, err
		}

		user, err := app.DB().GetUserById(ctx, token.UserId)
		if err != nil {
			return nil, InvalidAuth("invalid api token")
		}

		return &user, nil
	}

	authHeader := c.Request().Header.Get("Authorization")
	tokenString := parseAuthHeader(authHeader)
	if tokenString == "" {
		return nil, InvalidAuth("missing or malformed authorization header")
	}

	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}

		return []byte(app.Config().JwtSecret), nil
	})
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, InvalidAuth("token expired")
		}

		return nil, InvalidAuth("invalid authorization token")
	}

	jwtValidator := jwt.NewValidator(jwt.WithIssuedAt())

	err = jwtValidator.Validate(token.Claims)
	if err != nil {
		return nil, InvalidAuth("invalid authorization token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, InvalidAuth("invalid authorization token")
	}

	userId, ok := claims["userId"].(string)
	if !ok {
		return nil, InvalidAuth("invalid authorization token")
	}

	user, err := app.DB().GetUserById(ctx, userId)
	if err != nil {
		return nil, InvalidAuth("invalid authorization token")
	}

	return &user, nil
}

func ConvertURL(c pyrin.Context, path string) string {
	host := c.Request().Host

	scheme := "http"

	h := c.Request().Header.Get("X-Forwarded-Proto")
	if h != "" {
		scheme = h
	}

	return fmt.Sprintf("%s://%s%s", scheme, host, path)
}

func nonNilSlice[T any](values []T) []T {
	if values == nil {
		return []T{}
	}

	return values
}

func getPageParams(q url.Values, defaultPerPage int) types.PageParams {
	perPage := defaultPerPage
	page := 0

	if s := q.Get("perPage"); s != "" {
		i, _ := strconv.Atoi(s)
		if i > 0 {
			perPage = i
		}
	}

	if s := q.Get("page"); s != "" {
		i, _ := strconv.Atoi(s)
		page = i
	}

	if page < 0 {
		page = 0
	}

	return types.PageParams{
		PerPage: perPage,
		Page:    page,
	}
}

func getQueryParams(q url.Values) types.QueryParams {
	return types.QueryParams{
		Filter: q.Get("filter"),
		Sort:   q.Get("sort"),
	}
}

func handleDatabaseQueryError(err error) error {
	var queryErr *database.QueryError
	if errors.As(err, &queryErr) {
		var filterErr, sortErr error
		if queryErr.Filter != nil {
			filterErr = queryErr.Filter
		}
		if queryErr.Sort != nil {
			sortErr = queryErr.Sort
		}
		return QueryError(filterErr, sortErr)
	}

	return nil
}

func parseIntQuery(q url.Values, name string, defaultVal int) int {
	s := q.Get(name)
	if s != "" {
		v, err := strconv.Atoi(s)
		if err == nil {
			return v
		}
	}

	return defaultVal
}

func parseOptionalBoolQuery(q url.Values, name string) (*bool, error) {
	s := strings.TrimSpace(q.Get(name))
	if s == "" {
		return nil, nil
	}

	v, err := strconv.ParseBool(s)
	if err != nil {
		return nil, InvalidParam(name)
	}

	return &v, nil
}

func parseOptionalIntQuery(q url.Values, name string) (*int, error) {
	s := strings.TrimSpace(q.Get(name))
	if s == "" {
		return nil, nil
	}

	v, err := strconv.Atoi(s)
	if err != nil {
		return nil, InvalidParam(name)
	}

	return &v, nil
}

func formatTime(ms int64) string {
	return time.UnixMilli(ms).UTC().Format(time.RFC3339)
}
