package app

import (
	"context"
	"log/slog"

	"github.com/nanoteck137/refinery/build"
	"github.com/nanoteck137/refinery/config"
	"github.com/nanoteck137/refinery/database"
	"github.com/nanoteck137/refinery/database/migrations"
	"github.com/nanoteck137/refinery/forgejo"
	"github.com/nanoteck137/refinery/jobs"
	"github.com/nanoteck137/refinery/service"
	"github.com/nanoteck137/refinery/tasks"
	"github.com/nanoteck137/refinery/tools/broker"
)

type App struct {
	db     *database.Database
	config *config.Config

	filesystemService         *service.FilesystemService
	authService               *service.AuthService
	userService               *service.UserService
	projectService            *service.ProjectService
	registryService           *service.RegistryService
	webhookTargetService      *service.WebhookTargetService
	webhookDeliveryService    *service.WebhookDeliveryService
	buildService              *service.BuildService
	taskService               *service.TaskService
	notificationService       *service.NotificationService
	notificationCenterService *service.NotificationCenterService
	jobService                *service.JobService
	forgejoClient             *forgejo.Client

	broker *broker.Broker
}

func (app *App) Config() *config.Config {
	return app.config
}

func (app *App) DB() *database.Database {
	return app.db
}

func (app *App) Broker() *broker.Broker {
	return app.broker
}

func (app *App) FilesystemService() *service.FilesystemService {
	return app.filesystemService
}

func (app *App) AuthService() *service.AuthService {
	return app.authService
}

func (app *App) UserService() *service.UserService {
	return app.userService
}

func (app *App) ProjectService() *service.ProjectService {
	return app.projectService
}

func (app *App) RegistryService() *service.RegistryService {
	return app.registryService
}

func (app *App) WebhookTargetService() *service.WebhookTargetService {
	return app.webhookTargetService
}

func (app *App) WebhookDeliveryService() *service.WebhookDeliveryService {
	return app.webhookDeliveryService
}

func (app *App) BuildService() *service.BuildService {
	return app.buildService
}

func (app *App) TaskService() *service.TaskService {
	return app.taskService
}

func (app *App) JobService() *service.JobService {
	return app.jobService
}

func (app *App) NotificationService() *service.NotificationService {
	return app.notificationService
}

func (app *App) NotificationCenterService() *service.NotificationCenterService {
	return app.notificationCenterService
}

func (app *App) ForgejoClient() *forgejo.Client {
	return app.forgejoClient
}

func (app *App) Bootstrap() error {
	var err error

	app.filesystemService = service.NewFilesystemService(
		slog.With(slog.String("service", "filesystem")),
		app.config.DataDir,
	)

	err = app.filesystemService.EnsureBaseDirs()
	if err != nil {
		return err
	}

	app.db, err = database.Open(app.filesystemService.DatabaseFile())
	if err != nil {
		return err
	}

	if app.config.RunMigrations {
		err = migrations.RunMigrateUp(context.Background(), app.db)
		if err != nil {
			return err
		}
	}

	newServiceLogger := func(name string) *slog.Logger {
		return slog.With(slog.String("service", name))
	}

	app.broker = broker.NewBroker()

	app.notificationService = service.NewNotificationService(
		newServiceLogger("notification"),
		app.config,
	)

	if !app.notificationService.IsEnabled() {
		slog.Warn("notification service disabled, ntfy_base_url or ntfy_topic not set")
	}

	app.notificationCenterService = service.NewNotificationCenterService(
		newServiceLogger("notification-center"),
		app.db,
		app.broker,
	)

	app.taskService = service.NewTaskService(
		newServiceLogger("task"),
		app.broker,
	)

	app.jobService = service.NewJobService(
		newServiceLogger("job"),
		app.db,
		app.broker,
		app.notificationCenterService,
	)

	app.authService = service.NewAuthService(
		newServiceLogger("auth"),
		app.db,
		app.config,
	)

	app.userService = service.NewUserService(
		newServiceLogger("user"),
		app.db,
		app.broker,
	)

	app.projectService = service.NewProjectService(
		newServiceLogger("project"),
		app.db,
	)

	app.registryService = service.NewRegistryService(
		newServiceLogger("registry"),
		app.db,
	)

	app.webhookTargetService = service.NewWebhookTargetService(
		newServiceLogger("webhook-target"),
		app.db,
	)

	app.webhookDeliveryService = service.NewWebhookDeliveryService(
		newServiceLogger("webhook-delivery"),
		app.webhookTargetService,
	)

	app.forgejoClient = forgejo.New(
		newServiceLogger("forgejo"),
		app.config.Forgejo.BaseUrl,
		app.config.Forgejo.Token,
		app.config.Forgejo.Username,
	)

	app.buildService = service.NewBuildService(
		newServiceLogger("build"),
		app.db,
		app.projectService,
		app.forgejoClient,
		app.jobService,
		build.NewHostRunner(newServiceLogger("build-runner")),
		app.filesystemService,
		app.broker,
		app.notificationService,
		app.notificationCenterService,
		app.webhookDeliveryService,
	)

	app.broker.RegisterProducer(app.taskService)
	app.broker.RegisterProducer(app.jobService)

	taskList := []service.Task{
		tasks.NewAuthCleanupTask(app.jobService),
		tasks.NewJobsCleanupTask(app.jobService),
		tasks.NewTestTask(app.jobService),
		tasks.NewTagPollTask(
			app.jobService,
			app.config.Forgejo.TagPollInterval,
		),
	}

	for _, task := range taskList {
		err = app.taskService.AddTask(task)
		if err != nil {
			return err
		}
	}

	jobList := []service.Job{
		jobs.NewAuthCleanupJob(app.authService),
		jobs.NewJobsCleanupJob(app.jobService),
		jobs.NewTestJob(),
		jobs.NewBuildRunJob(app.buildService),
		jobs.NewTagPollJob(app.buildService),
	}

	for _, job := range jobList {
		err = app.jobService.AddJob(job)
		if err != nil {
			return err
		}
	}

	return nil
}

func (app *App) Start() {
	app.jobService.Start()
	app.taskService.Start()
	app.broker.Start()
}

func (app *App) Shutdown() error {
	app.jobService.Stop()
	app.taskService.Stop()

	return app.db.Close()
}

func NewApp(config *config.Config) *App {
	return &App{
		config: config,
	}
}
