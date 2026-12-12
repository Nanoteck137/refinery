package service

import (
	"context"
	"errors"
	"testing"

	"github.com/nanoteck137/refinery/build"
	"github.com/nanoteck137/refinery/database"
	"github.com/nanoteck137/refinery/forgejo"
)

func TestRegistryServiceCRUDAndPasswordSemantics(t *testing.T) {
	ctx := context.Background()
	logger := testLogger()
	db := newTestDatabase(t)

	svc := NewRegistryService(logger, db)

	registry, err := svc.Create(ctx, CreateRegistryParams{
		Name:     "nanoteck137",
		BasePath: "https://forgejo.nanoteck137.net/nanoteck137/",
		Username: "nanoteck137",
		Password: "secret",
	})
	if err != nil {
		t.Fatalf("create registry: %v", err)
	}

	if registry.BasePath != "forgejo.nanoteck137.net/nanoteck137" {
		t.Fatalf("base path = %q", registry.BasePath)
	}
	if registry.Password != "secret" {
		t.Fatal("password not stored")
	}

	newName := "Forgejo"
	updated, err := svc.Update(ctx, UpdateRegistryParams{
		RegistryId: registry.Id,
		Name:       &newName,
	})
	if err != nil {
		t.Fatalf("update registry: %v", err)
	}
	if updated.Name != "Forgejo" {
		t.Fatalf("name = %q", updated.Name)
	}
	if updated.Password != "secret" {
		t.Fatal("blank password update should keep the current password")
	}

	empty := ""
	updated, err = svc.Update(ctx, UpdateRegistryParams{
		RegistryId: registry.Id,
		Password:   &empty,
	})
	if err != nil {
		t.Fatalf("update empty password: %v", err)
	}
	if updated.Password != "secret" {
		t.Fatal("empty password without clear should keep the current password")
	}

	updated, err = svc.Update(ctx, UpdateRegistryParams{
		RegistryId:    registry.Id,
		ClearPassword: true,
	})
	if err != nil {
		t.Fatalf("clear password: %v", err)
	}
	if updated.Password != "" {
		t.Fatal("password was not cleared")
	}

	_, err = svc.Create(ctx, CreateRegistryParams{
		Name:     "Forgejo",
		BasePath: "other.example.com/owner",
	})
	if !errors.Is(err, ErrRegistryAlreadyExists) {
		t.Fatalf("duplicate error = %v", err)
	}

	if err := svc.Delete(ctx, registry.Id); err != nil {
		t.Fatalf("delete registry: %v", err)
	}

	_, err = svc.Get(ctx, GetRegistryParams{RegistryId: registry.Id})
	if !errors.Is(err, ErrRegistryNotFound) {
		t.Fatalf("get deleted registry error = %v", err)
	}
}

func TestRegistryCannotBeDeletedInUse(t *testing.T) {
	ctx := context.Background()
	logger := testLogger()
	db := newTestDatabase(t)

	registryService := NewRegistryService(logger, db)
	projectService := NewProjectService(logger, db)

	registry, err := registryService.Create(ctx, CreateRegistryParams{
		Name:     "Forgejo",
		BasePath: "forgejo.example.com/owner",
		Username: "owner",
		Password: "secret",
	})
	if err != nil {
		t.Fatalf("create registry: %v", err)
	}

	project, err := projectService.CreateProject(ctx, CreateProjectParams{
		Name:       "App",
		RepoOwner:  "owner",
		RepoName:   "app",
		Image:      "app",
		RegistryId: &registry.Id,
		Enabled:    true,
	})
	if err != nil {
		t.Fatalf("create project: %v", err)
	}

	if !project.RegistryId.Valid || project.RegistryId.String != registry.Id {
		t.Fatal("project registry id was not stored")
	}

	err = registryService.Delete(ctx, registry.Id)
	if !errors.Is(err, ErrRegistryInUse) {
		t.Fatalf("delete in-use registry error = %v", err)
	}
}

func TestProjectRejectsMissingRegistry(t *testing.T) {
	ctx := context.Background()
	logger := testLogger()
	db := newTestDatabase(t)
	projectService := NewProjectService(logger, db)

	missing := "does-not-exist"

	_, err := projectService.CreateProject(ctx, CreateProjectParams{
		Name:       "App",
		RepoOwner:  "owner",
		RepoName:   "app",
		Image:      "app",
		RegistryId: &missing,
		Enabled:    true,
	})
	if !errors.Is(err, ErrProjectServiceRegistryNotFound) {
		t.Fatalf("error = %v, want ErrProjectServiceRegistryNotFound", err)
	}
}

func TestBuildResolvesRegistryImageAndCredentials(t *testing.T) {
	ctx := context.Background()
	logger := testLogger()
	db := newTestDatabase(t)

	registryService := NewRegistryService(logger, db)
	projectService := NewProjectService(logger, db)

	registry, err := registryService.Create(ctx, CreateRegistryParams{
		Name:     "Forgejo",
		BasePath: "forgejo.example.com/owner",
		Username: "owner",
		Password: "secret",
	})
	if err != nil {
		t.Fatalf("create registry: %v", err)
	}

	project, err := projectService.CreateProject(ctx, CreateProjectParams{
		Name:       "App",
		RepoOwner:  "owner",
		RepoName:   "app",
		Image:      "app-image",
		RegistryId: &registry.Id,
		Enabled:    true,
	})
	if err != nil {
		t.Fatalf("create project: %v", err)
	}

	buildId, err := db.CreateBuild(ctx, database.CreateBuildParams{
		ProjectId:   project.Id,
		TriggerType: database.BuildTriggerManual,
		RefType:     database.BuildRefTag,
		RefName:     "0.1.0",
		CommitSha:   "abcdef1234567890",
		Version:     "0.1.0",
		ImageTag:    "0.1.0",
	})
	if err != nil {
		t.Fatalf("create build: %v", err)
	}

	runner := &fakeRunner{
		result: build.Result{
			ImageRef: "forgejo.example.com/owner/app-image:0.1.0",
		},
	}

	svc := NewBuildService(
		logger,
		db,
		projectService,
		forgejo.New(logger, "https://forgejo.example.com", "", ""),
		nil,
		runner,
		NewFilesystemService(logger, t.TempDir()),
		nil,
		nil,
		nil,
		nil,
	)

	if err := svc.RunBuild(ctx, buildId); err != nil {
		t.Fatalf("run build: %v", err)
	}

	if runner.req.ImageName != "forgejo.example.com/owner/app-image" {
		t.Fatalf("image = %q", runner.req.ImageName)
	}
	if runner.req.RegistryUsername != "owner" {
		t.Fatalf("username = %q", runner.req.RegistryUsername)
	}
	if runner.req.RegistryPassword != "secret" {
		t.Fatalf("password = %q", runner.req.RegistryPassword)
	}
}
