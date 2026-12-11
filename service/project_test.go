package service

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"path/filepath"
	"testing"

	"github.com/nanoteck137/refinery/database"
	"github.com/nanoteck137/refinery/database/migrations"
)

func newTestProjectService(t *testing.T) *ProjectService {
	t.Helper()

	db, err := database.Open(filepath.Join(t.TempDir(), "data.db"))
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() {
		_ = db.Close()
	})

	if err := migrations.RunMigrateUp(context.Background(), db); err != nil {
		t.Fatalf("run migrations: %v", err)
	}

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return NewProjectService(logger, db)
}

func TestProjectServiceCRUD(t *testing.T) {
	ctx := context.Background()
	svc := newTestProjectService(t)

	project, err := svc.CreateProject(ctx, CreateProjectParams{
		Name:      "Tunebook",
		RepoOwner: "nanoteck137",
		RepoName:  "tunebook",
		Image:     "forgejo.nanoteck137.net/nanoteck137/tunebook",
		BuildTags: true,
		Enabled:   true,
	})
	if err != nil {
		t.Fatalf("create project: %v", err)
	}

	if project.Slug != "tunebook" {
		t.Fatalf("slug = %q, want tunebook", project.Slug)
	}
	if project.DefaultBranch != "main" {
		t.Fatalf("default branch = %q, want main", project.DefaultBranch)
	}
	if project.NixTarget != ".#docker" {
		t.Fatalf("nix target = %q, want .#docker", project.NixTarget)
	}
	if project.WebhookSecret == "" {
		t.Fatal("webhook secret was not generated")
	}

	_, err = svc.CreateProject(ctx, CreateProjectParams{
		Name:      "Tunebook duplicate",
		Slug:      "tunebook",
		RepoOwner: "nanoteck137",
		RepoName:  "tunebook",
		Image:     "example/tunebook",
	})
	if !errors.Is(err, ErrProjectServiceSlugExists) {
		t.Fatalf("duplicate slug error = %v, want ErrProjectServiceSlugExists", err)
	}

	newName := "Tunebook App"
	newImage := "example.com/nanoteck137/tunebook"
	enabled := false

	updated, err := svc.UpdateProject(ctx, UpdateProjectParams{
		ProjectId: project.Id,
		Name:      &newName,
		Image:     &newImage,
		Enabled:   &enabled,
	})
	if err != nil {
		t.Fatalf("update project: %v", err)
	}

	if updated.Name != newName || updated.Image != newImage || updated.Enabled {
		t.Fatalf("update did not apply: %+v", updated)
	}

	projects, err := svc.GetAllProjects(ctx)
	if err != nil {
		t.Fatalf("list projects: %v", err)
	}
	if len(projects) != 1 {
		t.Fatalf("project count = %d, want 1", len(projects))
	}

	refreshed, err := svc.RefreshWebhookSecret(ctx, project.Id)
	if err != nil {
		t.Fatalf("refresh webhook secret: %v", err)
	}
	if refreshed.WebhookSecret == "" || refreshed.WebhookSecret == project.WebhookSecret {
		t.Fatal("webhook secret was not refreshed")
	}

	if err := svc.DeleteProject(ctx, project.Id); err != nil {
		t.Fatalf("delete project: %v", err)
	}

	_, err = svc.GetProject(ctx, GetProjectParams{ProjectId: project.Id})
	if !errors.Is(err, ErrProjectServiceNotFound) {
		t.Fatalf("get deleted project error = %v, want ErrProjectServiceNotFound", err)
	}
}

func TestProjectServiceRejectsInvalidTagPattern(t *testing.T) {
	ctx := context.Background()
	svc := newTestProjectService(t)

	_, err := svc.CreateProject(ctx, CreateProjectParams{
		Name:       "Bad pattern",
		RepoOwner:  "nanoteck137",
		RepoName:   "bad-pattern",
		Image:      "example/bad-pattern",
		TagPattern: "[",
	})
	if !errors.Is(err, ErrProjectServiceInvalidTagPattern) {
		t.Fatalf("error = %v, want ErrProjectServiceInvalidTagPattern", err)
	}
}
