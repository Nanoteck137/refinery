package apis

import (
	"log/slog"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/nanoteck137/pyrin"
	"github.com/nanoteck137/refinery/app"
)

func RegisterApiHandlers(app *app.App, g pyrin.Group) {
	InstallSystemHandlers(app, g)
	InstallAuthHandlers(app, g)
	InstallUserHandlers(app, g)
	InstallRegistryHandlers(app, g)
	InstallWebhookTargetHandlers(app, g)
	InstallProjectHandlers(app, g)
	InstallForgejoHandlers(app, g)
	InstallBuildHandlers(app, g)
	InstallJobHandlers(app, g)
	InstallWebhookHandlers(app, g)
	InstallActivityHandlers(app, g)
	InstallNotificationHandlers(app, g)
}

func RegisterHandlers(app *app.App, router pyrin.Router) {
	RegisterApiHandlers(app, router.Group("/api/v1"))
	InstallStaticHandlers(app, router.Group("/"))
}

func Server(app *app.App) (*pyrin.Server, error) {
	s := pyrin.NewServer(&pyrin.ServerConfig{
		ErrorCallback: func(err error) {
			slog.Error("api error",
				slog.String("error", err.Error()),
			)
		},
		Middlewares: []pyrin.MiddlewareFunc{
			loggerMiddleware("server route"),
			corsMiddleware,
			middleware.Recoverer,
		},
	})

	RegisterHandlers(app, s)

	return s, nil
}
