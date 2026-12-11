package service

import (
	"context"
	"testing"

	"github.com/nanoteck137/refinery/build"
	"github.com/nanoteck137/refinery/database"
)

const promoteTagsJSON = `[
	{"name":"0.19.5","commit":{"sha":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}},
	{"name":"0.20.0","commit":{"sha":"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"}}
]`

func TestShouldPromoteLatest(t *testing.T) {
	ctx := context.Background()
	svc, db, projectService, _ := newPollTestService(t, promoteTagsJSON)

	project, err := projectService.CreateProject(ctx, CreateProjectParams{
		Name:          "App",
		RepoOwner:     "owner",
		RepoName:      "app",
		Image:         "registry.example.com/owner/app",
		TagPattern:    `^0\.`,
		PromoteLatest: true,
		Enabled:       true,
	})
	if err != nil {
		t.Fatalf("create project: %v", err)
	}

	tagBuild := func(version string) database.Build {
		return database.Build{
			RefType: database.BuildRefTag,
			Version: version,
		}
	}

	if !svc.shouldPromoteLatest(ctx, project, tagBuild("0.20.0")) {
		t.Fatal("newest tag should promote when nothing was promoted yet")
	}

	if svc.shouldPromoteLatest(ctx, project, tagBuild("0.19.5")) {
		t.Fatal("older tag must not promote when a newer tag exists")
	}

	setLatest := func(version string) database.Project {
		t.Helper()

		err := db.UpdateProject(ctx, project.Id, database.ProjectChanges{
			LatestVersion: database.Change[string]{
				Value:   version,
				Changed: true,
			},
		})
		if err != nil {
			t.Fatalf("set latest version: %v", err)
		}

		updated, err := projectService.GetProject(ctx, GetProjectParams{
			ProjectId: project.Id,
		})
		if err != nil {
			t.Fatalf("reload project: %v", err)
		}

		return updated
	}

	project = setLatest("0.20.0")

	if svc.shouldPromoteLatest(ctx, project, tagBuild("0.19.5")) {
		t.Fatal("older build must not downgrade latest")
	}

	if svc.shouldPromoteLatest(ctx, project, tagBuild("0.20.0")) {
		t.Fatal("same version must not promote twice")
	}

	project = setLatest("0.19.5")

	if !svc.shouldPromoteLatest(ctx, project, tagBuild("0.20.0")) {
		t.Fatal("newer build should promote over an older latest")
	}
}

func TestRunBuildUpdatesLatestVersionAfterPromotion(t *testing.T) {
	ctx := context.Background()
	svc, db, projectService, _ := newPollTestService(t, promoteTagsJSON)

	project, err := projectService.CreateProject(ctx, CreateProjectParams{
		Name:          "App",
		RepoOwner:     "owner",
		RepoName:      "app",
		Image:         "registry.example.com/owner/app",
		TagPattern:    `^0\.`,
		PromoteLatest: true,
		Enabled:       true,
	})
	if err != nil {
		t.Fatalf("create project: %v", err)
	}

	buildId, err := db.CreateBuild(ctx, database.CreateBuildParams{
		ProjectId:   project.Id,
		TriggerType: database.BuildTriggerManual,
		RefType:     database.BuildRefTag,
		RefName:     "0.20.0",
		CommitSha:   "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
		Version:     "0.20.0",
		ImageTag:    "0.20.0",
	})
	if err != nil {
		t.Fatalf("create build: %v", err)
	}

	runner := &fakeRunner{
		result: build.Result{
			ImageRef:       "registry.example.com/owner/app:0.20.0",
			ImageDigest:    "sha256:abc",
			PromotedLatest: true,
		},
	}

	svc.runner = runner

	if err := svc.RunBuild(ctx, buildId); err != nil {
		t.Fatalf("run build: %v", err)
	}

	if !runner.req.PromoteLatest {
		t.Fatal("runner request did not enable latest promotion")
	}

	updated, err := projectService.GetProject(ctx, GetProjectParams{
		ProjectId: project.Id,
	})
	if err != nil {
		t.Fatalf("reload project: %v", err)
	}

	if updated.LatestVersion != "0.20.0" {
		t.Fatalf("latest version = %q, want 0.20.0", updated.LatestVersion)
	}
}
