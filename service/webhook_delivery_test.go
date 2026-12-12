package service

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWebhookDeliveryNotifyBuildSuccess(t *testing.T) {
	logger := testLogger()
	db := newTestDatabase(t)
	projectService := NewProjectService(logger, db)
	targetService := NewWebhookTargetService(logger, db)
	delivery := NewWebhookDeliveryService(logger, targetService)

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

	var gotImage string
	var gotSignature string

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			body, _ := io.ReadAll(r.Body)
			gotSignature = r.Header.Get("X-Drydock-Signature")

			var payload webhookImagePayload
			_ = json.Unmarshal(body, &payload)
			gotImage = payload.Image

			w.WriteHeader(http.StatusAccepted)
		},
	))
	defer server.Close()

	target, err := targetService.Create(context.Background(), CreateWebhookTargetParams{
		Name:   "Drydock",
		Url:    server.URL,
		Secret: "secret",
	})
	if err != nil {
		t.Fatalf("create target: %v", err)
	}

	err = targetService.SetProjectTargets(
		context.Background(), project.Id, []string{target.Id},
	)
	if err != nil {
		t.Fatalf("set project targets: %v", err)
	}

	errs := delivery.NotifyBuildSuccess(
		context.Background(),
		project,
		"registry.example.com/owner/app:1.0.0",
	)
	if len(errs) != 0 {
		t.Fatalf("delivery errors: %v", errs)
	}

	if gotImage != "registry.example.com/owner/app:1.0.0" {
		t.Fatalf("image = %q", gotImage)
	}

	mac := hmac.New(sha256.New, []byte("secret"))
	_, _ = mac.Write([]byte(`{"image":"registry.example.com/owner/app:1.0.0"}`))
	wantSignature := hex.EncodeToString(mac.Sum(nil))
	if gotSignature != wantSignature {
		t.Fatalf("signature = %q, want %q", gotSignature, wantSignature)
	}
}

func TestWebhookDeliverySkipsDisabledTargets(t *testing.T) {
	logger := testLogger()
	db := newTestDatabase(t)
	projectService := NewProjectService(logger, db)
	targetService := NewWebhookTargetService(logger, db)
	delivery := NewWebhookDeliveryService(logger, targetService)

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

	called := false
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			called = true
			w.WriteHeader(http.StatusOK)
		},
	))
	defer server.Close()

	target, err := targetService.Create(context.Background(), CreateWebhookTargetParams{
		Name:   "Drydock",
		Url:    server.URL,
		Secret: "secret",
	})
	if err != nil {
		t.Fatalf("create target: %v", err)
	}

	disabled := false
	_, err = targetService.Update(
		context.Background(),
		UpdateWebhookTargetParams{
			TargetId: target.Id,
			Enabled:  &disabled,
		},
	)
	if err != nil {
		t.Fatalf("disable target: %v", err)
	}

	err = targetService.SetProjectTargets(
		context.Background(), project.Id, []string{target.Id},
	)
	if err != nil {
		t.Fatalf("set project targets: %v", err)
	}

	errs := delivery.NotifyBuildSuccess(
		context.Background(),
		project,
		"registry.example.com/owner/app:1.0.0",
	)
	if len(errs) != 0 {
		t.Fatalf("delivery errors: %v", errs)
	}

	if called {
		t.Fatal("disabled target was called")
	}
}

func TestWebhookTargetDeleteInUse(t *testing.T) {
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

	target, err := targetService.Create(context.Background(), CreateWebhookTargetParams{
		Name:   "Drydock",
		Url:    "https://drydock.example.com/api/v1/webhooks/image",
		Secret: "secret",
	})
	if err != nil {
		t.Fatalf("create target: %v", err)
	}

	if err := targetService.SetProjectTargets(
		context.Background(), project.Id, []string{target.Id},
	); err != nil {
		t.Fatalf("set project targets: %v", err)
	}

	if err := targetService.Delete(
		context.Background(), target.Id,
	); err != ErrWebhookTargetInUse {
		t.Fatalf("delete error = %v, want in use", err)
	}

}
