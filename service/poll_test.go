package service

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/nanoteck137/refinery/database"
	"github.com/nanoteck137/refinery/forgejo"
)

const pollTagsJSON = `[
	{"name":"0.19.0","commit":{"sha":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}},
	{"name":"nightly","commit":{"sha":"cccccccccccccccccccccccccccccccccccccccc"}},
	{"name":"0.20.0","commit":{"sha":"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"}},
	{"name":"1.0.0","commit":{"sha":"dddddddddddddddddddddddddddddddddddddddd"}}
]`

func newPollTestService(
	t *testing.T,
	tagsJSON string,
) (*BuildService, *database.Database, *ProjectService, *JobService) {
	t.Helper()

	logger := testLogger()
	db := newTestDatabase(t)

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/api/v1/repos/owner/app/tags" {
				http.NotFound(w, r)
				return
			}

			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, tagsJSON)
		},
	))
	t.Cleanup(server.Close)

	filesystem := NewFilesystemService(logger, t.TempDir())
	projectService := NewProjectService(logger, db)
	jobService := NewJobService(logger, db, nil, nil)

	if err := jobService.AddJob(fakeJob{}); err != nil {
		t.Fatalf("add fake job: %v", err)
	}

	svc := NewBuildService(
		logger,
		db,
		projectService,
		forgejo.New(logger, server.URL, "", ""),
		jobService,
		nil,
		filesystem,
		nil,
		nil,
		nil,
		nil,
	)

	return svc, db, projectService, jobService
}

func TestBuildServicePollProjectQueuesNewSemverTags(t *testing.T) {
	ctx := context.Background()
	svc, db, projectService, _ := newPollTestService(t, pollTagsJSON)

	project, err := projectService.CreateProject(ctx, CreateProjectParams{
		Name:       "App",
		RepoOwner:  "owner",
		RepoName:   "app",
		Image:      "registry.example.com/owner/app",
		TagPattern: `^0\.`,
		BuildTags:  true,
		Enabled:    true,
	})
	if err != nil {
		t.Fatalf("create project: %v", err)
	}

	err = db.UpdateProject(ctx, project.Id, database.ProjectChanges{
		LastSeenTag: database.Change[string]{
			Value:   "0.19.0",
			Changed: true,
		},
	})
	if err != nil {
		t.Fatalf("seed last seen tag: %v", err)
	}

	project, err = projectService.GetProject(ctx, GetProjectParams{
		ProjectId: project.Id,
	})
	if err != nil {
		t.Fatalf("reload project: %v", err)
	}

	if err := svc.PollProject(ctx, project); err != nil {
		t.Fatalf("poll project: %v", err)
	}

	builds, err := svc.GetBuildsForProject(ctx, project.Id, 10)
	if err != nil {
		t.Fatalf("get builds: %v", err)
	}

	if len(builds) != 1 {
		t.Fatalf("builds = %d, want 1", len(builds))
	}

	build := builds[0]
	if build.RefName != "0.20.0" {
		t.Fatalf("ref = %q, want 0.20.0", build.RefName)
	}
	if build.TriggerType != database.BuildTriggerPoll {
		t.Fatalf("trigger = %q, want poll", build.TriggerType)
	}
	if build.CommitSha != "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb" {
		t.Fatalf("commit = %q", build.CommitSha)
	}

	updated, err := projectService.GetProject(ctx, GetProjectParams{
		ProjectId: project.Id,
	})
	if err != nil {
		t.Fatalf("reload project after poll: %v", err)
	}

	if updated.LastSeenTag != "0.20.0" {
		t.Fatalf("last seen tag = %q, want 0.20.0", updated.LastSeenTag)
	}
	if updated.LastPolledAt == 0 {
		t.Fatal("last polled at was not set")
	}
}

func TestBuildServicePollProjectSkipsWebhookBuiltTag(t *testing.T) {
	ctx := context.Background()
	svc, db, projectService, _ := newPollTestService(t, pollTagsJSON)

	project, err := projectService.CreateProject(ctx, CreateProjectParams{
		Name:       "App",
		RepoOwner:  "owner",
		RepoName:   "app",
		Image:      "registry.example.com/owner/app",
		TagPattern: `^0\.`,
		BuildTags:  true,
		Enabled:    true,
	})
	if err != nil {
		t.Fatalf("create project: %v", err)
	}

	err = db.UpdateProject(ctx, project.Id, database.ProjectChanges{
		LastSeenTag: database.Change[string]{
			Value:   "0.19.0",
			Changed: true,
		},
	})
	if err != nil {
		t.Fatalf("seed last seen tag: %v", err)
	}

	webhookBuild, err := svc.CreateBuild(ctx, CreateBuildParams{
		ProjectId:   project.Id,
		TriggerType: database.BuildTriggerWebhook,
		RefType:     database.BuildRefTag,
		RefName:     "0.20.0",
		CommitSha:   "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
	})
	if err != nil {
		t.Fatalf("webhook build: %v", err)
	}

	// Let the webhook build finish so the active-build guard no longer applies.
	if err := db.CompleteBuild(
		ctx, webhookBuild.Id, "image", "sha256:abc", false,
	); err != nil {
		t.Fatalf("complete webhook build: %v", err)
	}

	project, err = projectService.GetProject(ctx, GetProjectParams{
		ProjectId: project.Id,
	})
	if err != nil {
		t.Fatalf("reload project: %v", err)
	}

	if project.LastSeenTag != "0.20.0" {
		t.Fatalf("last seen tag = %q, want 0.20.0", project.LastSeenTag)
	}

	if err := svc.PollProject(ctx, project); err != nil {
		t.Fatalf("poll project: %v", err)
	}

	builds, err := svc.GetBuildsForProject(ctx, project.Id, 10)
	if err != nil {
		t.Fatalf("get builds: %v", err)
	}
	if len(builds) != 1 {
		t.Fatalf("builds = %d, want 1 (webhook only)", len(builds))
	}
	if builds[0].TriggerType != database.BuildTriggerWebhook {
		t.Fatalf("trigger = %q, want webhook", builds[0].TriggerType)
	}
}

func TestBuildServicePollProjectBaselinesOnFirstPoll(t *testing.T) {
	ctx := context.Background()
	svc, _, projectService, _ := newPollTestService(t, pollTagsJSON)

	project, err := projectService.CreateProject(ctx, CreateProjectParams{
		Name:       "App",
		RepoOwner:  "owner",
		RepoName:   "app",
		Image:      "registry.example.com/owner/app",
		TagPattern: `^0\.`,
		BuildTags:  true,
		Enabled:    true,
	})
	if err != nil {
		t.Fatalf("create project: %v", err)
	}

	if err := svc.PollProject(ctx, project); err != nil {
		t.Fatalf("poll project: %v", err)
	}

	builds, err := svc.GetBuildsForProject(ctx, project.Id, 10)
	if err != nil {
		t.Fatalf("get builds: %v", err)
	}
	if len(builds) != 0 {
		t.Fatalf("builds = %d, want 0 on baseline", len(builds))
	}

	updated, err := projectService.GetProject(ctx, GetProjectParams{
		ProjectId: project.Id,
	})
	if err != nil {
		t.Fatalf("reload project: %v", err)
	}

	if updated.LastSeenTag != "0.20.0" {
		t.Fatalf("last seen tag = %q, want 0.20.0", updated.LastSeenTag)
	}
}
