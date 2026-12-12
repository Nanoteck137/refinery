package service

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/nanoteck137/refinery"
	"github.com/nanoteck137/refinery/database"
)

const webhookDeliveryTimeout = 10 * time.Second

type WebhookDeliveryService struct {
	logger *slog.Logger

	targets *WebhookTargetService
	client  *http.Client
}

func NewWebhookDeliveryService(
	logger *slog.Logger,
	targets *WebhookTargetService,
) *WebhookDeliveryService {
	return &WebhookDeliveryService{
		logger:  logger,
		targets: targets,
		client: &http.Client{
			Timeout: webhookDeliveryTimeout,
		},
	}
}

type webhookImagePayload struct {
	Image string `json:"image"`
}

func (s *WebhookDeliveryService) NotifyBuildSuccess(
	ctx context.Context,
	project database.Project,
	imageRef string,
) []error {
	if s == nil || s.targets == nil || imageRef == "" {
		return nil
	}

	targets, err := s.targets.db.GetEnabledWebhookTargetsForProject(
		ctx, project.Id,
	)
	if err != nil {
		return []error{fmt.Errorf("get webhook targets: %w", err)}
	}

	if len(targets) == 0 {
		return nil
	}

	payload, err := json.Marshal(webhookImagePayload{Image: imageRef})
	if err != nil {
		return []error{fmt.Errorf("marshal webhook payload: %w", err)}
	}

	errs := make([]error, 0)
	var mu sync.Mutex
	var wg sync.WaitGroup

	for _, target := range targets {
		target := target
		wg.Add(1)

		go func() {
			defer wg.Done()

			if err := s.send(ctx, target, payload); err != nil {
				s.logger.Error(
					"send image webhook",
					"target", target.Name,
					"url", target.Url,
					"project", project.Slug,
					"image", imageRef,
					"err", err,
				)

				mu.Lock()
				errs = append(errs, fmt.Errorf(
					"target %s: %w", target.Name, err,
				))
				mu.Unlock()
			}
		}()
	}

	wg.Wait()

	return errs
}

func (s *WebhookDeliveryService) send(
	ctx context.Context,
	target database.WebhookTarget,
	payload []byte,
) error {
	requestCtx, cancel := context.WithTimeout(ctx, webhookDeliveryTimeout)
	defer cancel()

	request, err := http.NewRequestWithContext(
		requestCtx,
		http.MethodPost,
		target.Url,
		bytes.NewReader(payload),
	)
	if err != nil {
		return err
	}

	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("User-Agent", refinery.AppName+"/"+refinery.Version)
	request.Header.Set(
		"X-Drydock-Signature",
		signWebhookPayload(target.Secret, payload),
	)

	response, err := s.client.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()

	if response.StatusCode < 200 || response.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(response.Body, 1024))
		return fmt.Errorf(
			"webhook returned %s: %s",
			response.Status,
			string(body),
		)
	}

	return nil
}

func signWebhookPayload(secret string, payload []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write(payload)
	return hex.EncodeToString(mac.Sum(nil))
}
