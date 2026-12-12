package service

import (
	"context"
	"testing"
)

func TestWebhookTargetProjectIdsEmpty(t *testing.T) {
	logger := testLogger()
	db := newTestDatabase(t)
	projectService := NewProjectService(logger, db)
	targetService := NewWebhookTargetService(logger, db)

	project, err := projectService.CreateProject(context.Background(), CreateProjectParams{
		Name:      "App",
		RepoOwner: "owner",
		RepoName:  "app",
		Image:     "registry.example.com/owner/app",
		Enabled:   true,
	})
	if err != nil {
		t.Fatalf("create project: %v", err)
	}

	ids, err := targetService.GetProjectTargetIds(context.Background(), project.Id)
	if err != nil {
		t.Fatalf("get target ids: %v", err)
	}
	if ids == nil {
		t.Fatal("target ids must be an empty slice, not nil")
	}
	if len(ids) != 0 {
		t.Fatalf("target ids = %#v", ids)
	}
}
