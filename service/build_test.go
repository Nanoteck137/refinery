package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nanoteck137/refinery/build"
	"github.com/nanoteck137/refinery/database"
	"github.com/nanoteck137/refinery/database/migrations"
	"github.com/nanoteck137/refinery/forgejo"
)

func newTestDatabase(t *testing.T) *database.Database {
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

	return db
}

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

type fakeRunner struct {
	result build.Result
	err    error
	req    build.Request
}

func (r *fakeRunner) Run(ctx context.Context, req build.Request) (build.Result, error) {
	r.req = req
	fmt.Fprintln(req.Log, "hello from runner")
	return r.result, r.err
}

type fakeJob struct{}

func (fakeJob) Info() JobInfo {
	return JobInfo{
		Name:        BuildRunJob,
		DisplayName: "Build",
	}
}

func (fakeJob) Run(ctx context.Context, data string) error {
	return nil
}

func TestBuildServiceRunBuildSuccess(t *testing.T) {
	ctx := context.Background()
	logger := testLogger()
	db := newTestDatabase(t)

	dataDir := t.TempDir()
	filesystem := NewFilesystemService(logger, dataDir)
	projectService := NewProjectService(logger, db)

	project, err := projectService.CreateProject(ctx, CreateProjectParams{
		Name:      "App",
		RepoOwner: "owner",
		RepoName:  "app",
		Image:     "registry.example.com/owner/app",
		Enabled:   true,
	})
	if err != nil {
		t.Fatalf("create project: %v", err)
	}

	buildId, err := db.CreateBuild(ctx, database.CreateBuildParams{
		ProjectId:   project.Id,
		TriggerType: database.BuildTriggerManual,
		RefType:     database.BuildRefTag,
		RefName:     "v1.0.0",
		CommitSha:   "abcdef1234567890",
		Version:     "1.0.0",
		ImageTag:    "v1.0.0",
	})
	if err != nil {
		t.Fatalf("create build: %v", err)
	}

	runner := &fakeRunner{
		result: build.Result{
			ImageRef:       "registry.example.com/owner/app:v1.0.0",
			ImageDigest:    "sha256:abc",
			PromotedLatest: false,
		},
	}

	svc := NewBuildService(
		logger,
		db,
		projectService,
		forgejo.New(logger, "https://forgejo.example.com", "", ""),
		nil,
		runner,
		filesystem,
		nil,
		nil,
		nil,
		nil,
	)

	if err := svc.RunBuild(ctx, buildId); err != nil {
		t.Fatalf("run build: %v", err)
	}

	item, err := svc.GetBuild(ctx, buildId)
	if err != nil {
		t.Fatalf("get build: %v", err)
	}

	if item.Status != database.BuildStatusSuccess {
		t.Fatalf("status = %q, want success", item.Status)
	}
	if item.ImageRef != runner.result.ImageRef {
		t.Fatalf("image ref = %q, want %q", item.ImageRef, runner.result.ImageRef)
	}
	if item.ImageDigest != runner.result.ImageDigest {
		t.Fatalf("digest = %q, want %q", item.ImageDigest, runner.result.ImageDigest)
	}
	if item.FinishedAt == 0 {
		t.Fatal("finished_at was not set")
	}

	logPath := filepath.Join(dataDir, "builds", buildId+".log")
	logData, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatalf("read build log: %v", err)
	}
	if !strings.Contains(string(logData), "hello from runner") {
		t.Fatalf("log did not contain runner output: %q", string(logData))
	}
}

func TestBuildServiceRunBuildFailure(t *testing.T) {
	ctx := context.Background()
	logger := testLogger()
	db := newTestDatabase(t)

	filesystem := NewFilesystemService(logger, t.TempDir())
	projectService := NewProjectService(logger, db)

	project, err := projectService.CreateProject(ctx, CreateProjectParams{
		Name:      "App",
		RepoOwner: "owner",
		RepoName:  "app",
		Image:     "registry.example.com/owner/app",
		Enabled:   true,
	})
	if err != nil {
		t.Fatalf("create project: %v", err)
	}

	buildId, err := db.CreateBuild(ctx, database.CreateBuildParams{
		ProjectId:   project.Id,
		TriggerType: database.BuildTriggerManual,
		RefType:     database.BuildRefTag,
		RefName:     "v1.0.0",
		CommitSha:   "abcdef1234567890",
		Version:     "1.0.0",
		ImageTag:    "v1.0.0",
	})
	if err != nil {
		t.Fatalf("create build: %v", err)
	}

	runner := &fakeRunner{err: errors.New("nix build failed")}

	svc := NewBuildService(
		logger,
		db,
		projectService,
		forgejo.New(logger, "https://forgejo.example.com", "", ""),
		nil,
		runner,
		filesystem,
		nil,
		nil,
		nil,
		nil,
	)

	if err := svc.RunBuild(ctx, buildId); err == nil {
		t.Fatal("expected build error")
	}

	item, err := svc.GetBuild(ctx, buildId)
	if err != nil {
		t.Fatalf("get build: %v", err)
	}

	if item.Status != database.BuildStatusFailed {
		t.Fatalf("status = %q, want failed", item.Status)
	}
	if !strings.Contains(item.Error, "nix build failed") {
		t.Fatalf("error = %q", item.Error)
	}
}

func TestBuildServiceCreateBuildResolvesTag(t *testing.T) {
	ctx := context.Background()
	logger := testLogger()
	db := newTestDatabase(t)

	forgejoServer := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/api/v1/repos/owner/app/tags" {
				http.NotFound(w, r)
				return
			}

			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `[
				{"name":"v1.2.3","commit":{"sha":"abcdef1234567890","message":"release"}}
			]`)
		},
	))
	defer forgejoServer.Close()

	filesystem := NewFilesystemService(logger, t.TempDir())
	projectService := NewProjectService(logger, db)
	jobService := NewJobService(logger, db, nil, nil)

	if err := jobService.AddJob(fakeJob{}); err != nil {
		t.Fatalf("add fake job: %v", err)
	}

	project, err := projectService.CreateProject(ctx, CreateProjectParams{
		Name:      "App",
		RepoOwner: "owner",
		RepoName:  "app",
		Image:     "registry.example.com/owner/app",
		Enabled:   true,
	})
	if err != nil {
		t.Fatalf("create project: %v", err)
	}

	svc := NewBuildService(
		logger,
		db,
		projectService,
		forgejo.New(logger, forgejoServer.URL, "", ""),
		jobService,
		nil,
		filesystem,
		nil,
		nil,
		nil,
		nil,
	)

	item, err := svc.CreateBuild(ctx, CreateBuildParams{
		ProjectId:   project.Id,
		TriggerType: database.BuildTriggerManual,
		RefType:     database.BuildRefTag,
		RefName:     "v1.2.3",
	})
	if err != nil {
		t.Fatalf("create build: %v", err)
	}

	if item.Status != database.BuildStatusQueued {
		t.Fatalf("status = %q, want queued", item.Status)
	}
	if item.CommitSha != "abcdef1234567890" {
		t.Fatalf("commit = %q", item.CommitSha)
	}
	if item.Version != "1.2.3" {
		t.Fatalf("version = %q, want 1.2.3", item.Version)
	}
	if item.ImageTag != "v1.2.3" {
		t.Fatalf("image tag = %q, want v1.2.3", item.ImageTag)
	}

	jobs, err := db.GetPendingJobs(ctx, 10)
	if err != nil {
		t.Fatalf("get pending jobs: %v", err)
	}
	if len(jobs) != 1 {
		t.Fatalf("pending jobs = %d, want 1", len(jobs))
	}

	_, err = svc.CreateBuild(ctx, CreateBuildParams{
		ProjectId:   project.Id,
		TriggerType: database.BuildTriggerManual,
		RefType:     database.BuildRefTag,
		RefName:     "v1.2.3",
	})
	if !errors.Is(err, ErrBuildServiceAlreadyActive) {
		t.Fatalf("duplicate error = %v, want ErrBuildServiceAlreadyActive", err)
	}
}
