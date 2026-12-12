package service

import (
	"context"
	"errors"
	"log/slog"
	"net/url"
	"strings"

	"github.com/nanoteck137/refinery/database"
)

var webhookTargetErr = NewServiceErrCreator("webhook-target")

var (
	ErrWebhookTargetNotFound = webhookTargetErr.New("webhook target not found")
	ErrWebhookTargetInUse    = webhookTargetErr.New("webhook target is in use")
	ErrWebhookTargetInvalid  = webhookTargetErr.New("invalid webhook target")
)

type WebhookTargetService struct {
	logger *slog.Logger

	db *database.Database
}

func NewWebhookTargetService(
	logger *slog.Logger,
	db *database.Database,
) *WebhookTargetService {
	return &WebhookTargetService{
		logger: logger,
		db:     db,
	}
}

func (s *WebhookTargetService) GetAll(
	ctx context.Context,
) ([]database.WebhookTarget, error) {
	targets, err := s.db.GetAllWebhookTargets(ctx)
	if err != nil {
		return nil, webhookTargetErr.Wrap("get all webhook targets", err)
	}

	return targets, nil
}

type GetWebhookTargetParams struct {
	TargetId string
}

func (s *WebhookTargetService) Get(
	ctx context.Context,
	params GetWebhookTargetParams,
) (database.WebhookTarget, error) {
	target, err := s.db.GetWebhookTargetById(ctx, params.TargetId)
	if err != nil {
		if errors.Is(err, database.ErrItemNotFound) {
			return database.WebhookTarget{}, ErrWebhookTargetNotFound
		}

		return database.WebhookTarget{}, webhookTargetErr.Wrap(
			"get webhook target", err,
		)
	}

	return target, nil
}

type CreateWebhookTargetParams struct {
	Name   string
	Url    string
	Secret string
}

func (s *WebhookTargetService) Create(
	ctx context.Context,
	params CreateWebhookTargetParams,
) (database.WebhookTarget, error) {
	params.Name = strings.TrimSpace(params.Name)
	params.Url = strings.TrimSpace(params.Url)
	params.Secret = strings.TrimSpace(params.Secret)

	if params.Name == "" || params.Secret == "" {
		return database.WebhookTarget{}, ErrWebhookTargetInvalid
	}

	if err := validateWebhookURL(params.Url); err != nil {
		return database.WebhookTarget{}, ErrWebhookTargetInvalid
	}

	id, err := s.db.CreateWebhookTarget(ctx, database.CreateWebhookTargetParams{
		Name:   params.Name,
		Url:    params.Url,
		Secret: params.Secret,
	})
	if err != nil {
		return database.WebhookTarget{}, webhookTargetErr.Wrap(
			"create webhook target", err,
		)
	}

	return s.Get(ctx, GetWebhookTargetParams{TargetId: id})
}

type UpdateWebhookTargetParams struct {
	TargetId string

	Name    *string
	Url     *string
	Secret  *string
	Enabled *bool
}

func (s *WebhookTargetService) Update(
	ctx context.Context,
	params UpdateWebhookTargetParams,
) (database.WebhookTarget, error) {
	_, err := s.Get(ctx, GetWebhookTargetParams{TargetId: params.TargetId})
	if err != nil {
		return database.WebhookTarget{}, err
	}

	changes := database.WebhookTargetChanges{}

	if params.Name != nil {
		name := strings.TrimSpace(*params.Name)
		if name == "" {
			return database.WebhookTarget{}, ErrWebhookTargetInvalid
		}
		changes.Name = database.Change[string]{Value: name, Changed: true}
	}

	if params.Url != nil {
		targetUrl := strings.TrimSpace(*params.Url)
		if err := validateWebhookURL(targetUrl); err != nil {
			return database.WebhookTarget{}, ErrWebhookTargetInvalid
		}
		changes.Url = database.Change[string]{Value: targetUrl, Changed: true}
	}

	if params.Secret != nil {
		secret := strings.TrimSpace(*params.Secret)
		if secret != "" {
			changes.Secret = database.Change[string]{
				Value:   secret,
				Changed: true,
			}
		}
	}

	if params.Enabled != nil {
		changes.Enabled = database.Change[bool]{
			Value:   *params.Enabled,
			Changed: true,
		}
	}

	err = s.db.UpdateWebhookTarget(ctx, params.TargetId, changes)
	if err != nil {
		return database.WebhookTarget{}, webhookTargetErr.Wrap(
			"update webhook target", err,
		)
	}

	return s.Get(ctx, GetWebhookTargetParams{TargetId: params.TargetId})
}

func (s *WebhookTargetService) Delete(
	ctx context.Context,
	targetId string,
) error {
	_, err := s.Get(ctx, GetWebhookTargetParams{TargetId: targetId})
	if err != nil {
		return err
	}

	count, err := s.db.CountProjectsUsingWebhookTarget(ctx, targetId)
	if err != nil {
		return webhookTargetErr.Wrap("count projects for webhook target", err)
	}

	if count > 0 {
		return ErrWebhookTargetInUse
	}

	err = s.db.DeleteWebhookTarget(ctx, targetId)
	if err != nil {
		return webhookTargetErr.Wrap("delete webhook target", err)
	}

	return nil
}

func (s *WebhookTargetService) GetProjectTargetIds(
	ctx context.Context,
	projectId string,
) ([]string, error) {
	ids, err := s.db.GetProjectWebhookTargetIds(ctx, projectId)
	if err != nil {
		return nil, webhookTargetErr.Wrap("get project webhook targets", err)
	}

	if ids == nil {
		ids = []string{}
	}

	return ids, nil
}

func (s *WebhookTargetService) SetProjectTargets(
	ctx context.Context,
	projectId string,
	targetIds []string,
) error {
	seen := map[string]struct{}{}
	unique := make([]string, 0, len(targetIds))

	for _, targetId := range targetIds {
		targetId = strings.TrimSpace(targetId)
		if targetId == "" {
			continue
		}

		if _, ok := seen[targetId]; ok {
			continue
		}
		seen[targetId] = struct{}{}

		if _, err := s.Get(ctx, GetWebhookTargetParams{
			TargetId: targetId,
		}); err != nil {
			return err
		}

		unique = append(unique, targetId)
	}

	err := s.db.SetProjectWebhookTargets(ctx, projectId, unique)
	if err != nil {
		return webhookTargetErr.Wrap("set project webhook targets", err)
	}

	return nil
}

func validateWebhookURL(value string) error {
	parsed, err := url.Parse(value)
	if err != nil {
		return err
	}

	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return ErrWebhookTargetInvalid
	}

	if parsed.Host == "" {
		return ErrWebhookTargetInvalid
	}

	return nil
}
