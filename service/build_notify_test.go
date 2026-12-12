package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/nanoteck137/refinery/build"
	"github.com/nanoteck137/refinery/config"
	"github.com/nanoteck137/refinery/database"
	"github.com/nanoteck137/refinery/forgejo"
	"github.com/nanoteck137/refinery/types"
)

func TestBuildServiceRunBuildSendsNotifications(t *testing.T) {
	ctx := context.Background()
	logger := testLogger()
	db := newTestDatabase(t)

	var ntfyRequests int32
	ntfyServer := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			atomic.AddInt32(&ntfyRequests, 1)
			w.WriteHeader(http.StatusOK)
		},
	))
	defer ntfyServer.Close()

	userId, err := db.CreateUser(ctx, database.CreateUserParams{
		Email:       "admin@example.com",
		DisplayName: "Admin",
		Role:        types.RoleSuperUser,
	})
	if err != nil {
		t.Fatalf("create admin user: %v", err)
	}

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

	notifications := NewNotificationService(logger, &config.Config{
		NtfyBaseUrl: ntfyServer.URL,
		NtfyTopic:   "test",
	})
	notificationCenter := NewNotificationCenterService(logger, db, nil)

	runner := &fakeRunner{
		result: build.Result{
			ImageRef:    "registry.example.com/owner/app:v1.0.0",
			ImageDigest: "sha256:abc",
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
		notifications,
		notificationCenter,
		nil,
	)

	if err := svc.RunBuild(ctx, buildId); err != nil {
		t.Fatalf("run build: %v", err)
	}

	if got := atomic.LoadInt32(&ntfyRequests); got != 1 {
		t.Fatalf("ntfy requests = %d, want 1", got)
	}

	unread, err := db.CountUnreadNotifications(ctx, userId)
	if err != nil {
		t.Fatalf("count notifications: %v", err)
	}
	if unread != 1 {
		t.Fatalf("unread notifications = %d, want 1", unread)
	}
}
