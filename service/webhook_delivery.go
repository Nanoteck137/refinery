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
	"strings"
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

type WebhookTestResult struct {
	Ok              bool     `json:"ok"`
	StatusCode      int      `json:"statusCode"`
	Message         string   `json:"message"`
	MatchedProjects []string `json:"matchedProjects,omitempty"`
}

const webhookTestImage = "refinery-connection-test:latest"

func (s *WebhookDeliveryService) TestTarget(
	ctx context.Context,
	target database.WebhookTarget,
) WebhookTestResult {
	payload, err := json.Marshal(webhookImagePayload{Image: webhookTestImage})
	if err != nil {
		return WebhookTestResult{
			Ok:      false,
			Message: "Could not build test payload: " + err.Error(),
		}
	}

	requestCtx, cancel := context.WithTimeout(ctx, webhookDeliveryTimeout)
	defer cancel()

	request, err := s.newSignedRequest(requestCtx, target, payload)
	if err != nil {
		return WebhookTestResult{
			Ok:      false,
			Message: "Could not build request: " + err.Error(),
		}
	}

	response, err := s.client.Do(request)
	if err != nil {
		return WebhookTestResult{
			Ok:      false,
			Message: "Connection failed: " + err.Error(),
		}
	}
	defer response.Body.Close()

	body, _ := io.ReadAll(io.LimitReader(response.Body, 64<<10))

	result := WebhookTestResult{
		Ok:         response.StatusCode >= 200 && response.StatusCode < 300,
		StatusCode: response.StatusCode,
	}

	if !result.Ok {
		message := strings.TrimSpace(string(body))
		if message == "" {
			message = response.Status
		}
		result.Message = fmt.Sprintf("HTTP %d: %s", response.StatusCode, message)
		return result
	}

	var drydockResponse struct {
		Success bool `json:"success"`
		Data    struct {
			Matched []struct {
				Project  string   `json:"project"`
				Services []string `json:"services"`
			} `json:"matched"`
		} `json:"data"`
	}

	if err := json.Unmarshal(body, &drydockResponse); err == nil &&
		drydockResponse.Success {
		for _, match := range drydockResponse.Data.Matched {
			result.MatchedProjects = append(
				result.MatchedProjects,
				match.Project,
			)
		}

		if len(result.MatchedProjects) == 0 {
			result.Message = "Connected — no projects matched the test image"
		} else {
			result.Message = fmt.Sprintf(
				"Connected — matched %s",
				strings.Join(result.MatchedProjects, ", "),
			)
		}

		return result
	}

	result.Ok = false
	result.Message = "Connected, but the response was not a Drydock webhook response"
	return result
}

func (s *WebhookDeliveryService) newSignedRequest(
	ctx context.Context,
	target database.WebhookTarget,
	payload []byte,
) (*http.Request, error) {
	request, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		target.Url,
		bytes.NewReader(payload),
	)
	if err != nil {
		return nil, err
	}

	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("User-Agent", refinery.AppName+"/"+refinery.Version)
	request.Header.Set(
		"X-Drydock-Signature",
		signWebhookPayload(target.Secret, payload),
	)

	return request, nil
}

func (s *WebhookDeliveryService) send(
	ctx context.Context,
	target database.WebhookTarget,
	payload []byte,
) error {
	requestCtx, cancel := context.WithTimeout(ctx, webhookDeliveryTimeout)
	defer cancel()

	request, err := s.newSignedRequest(requestCtx, target, payload)
	if err != nil {
		return err
	}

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
