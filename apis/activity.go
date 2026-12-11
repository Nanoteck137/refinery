package apis

import (
	"net/http"

	"github.com/nanoteck137/pyrin"
	"github.com/nanoteck137/refinery/app"
	"github.com/nanoteck137/refinery/database"
)

type ActivityData struct {
	Id string `json:"id"`

	Type    string `json:"type"`
	Title   string `json:"title"`
	Message string `json:"message"`

	Created string `json:"created"`
}

type GetActivity struct {
	Activities []ActivityData `json:"activities"`
}

func ConvertDBActivity(activity database.Activity) ActivityData {
	return ActivityData{
		Id:      activity.Id,
		Type:    activity.Type,
		Title:   activity.Title,
		Message: activity.Message,
		Created: formatTime(activity.Created),
	}
}

func InstallActivityHandlers(app *app.App, group pyrin.Group) {
	group.Register(
		pyrin.ApiHandler{
			Name:         "GetActivity",
			Method:       http.MethodGet,
			Path:         "/activity",
			ResponseType: GetActivity{},
			HandlerFunc: func(c pyrin.Context) (any, error) {
				_, err := User(app, c)
				if err != nil {
					return nil, err
				}

				limit := parseIntQuery(
					c.Request().URL.Query(),
					"limit",
					100,
				)

				activity, err := app.DB().GetActivity(
					c.Request().Context(),
					limit,
				)
				if err != nil {
					return nil, err
				}

				res := GetActivity{
					Activities: make([]ActivityData, len(activity)),
				}

				for i, item := range activity {
					res.Activities[i] = ConvertDBActivity(item)
				}

				return res, nil
			},
		},
	)
}
