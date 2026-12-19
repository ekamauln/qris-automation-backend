package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/google/uuid"

	"qris-automation-backend/internal/config"
	"qris-automation-backend/internal/modules/webhook/model"
	"qris-automation-backend/internal/modules/webhook/repository"
	"qris-automation-backend/internal/platform/crypto"
	webhookClient "qris-automation-backend/internal/platform/webhook"
)

type WebhookService interface {
	RegisterEndpoint(ctx context.Context, url, events string) (*model.WebhookEndpoint, string, error)
	ListEndpoints(ctx context.Context) ([]model.WebhookEndpoint, error)
	DeleteEndpoint(ctx context.Context, id uuid.UUID) error
	EnqueueInvoiceEvent(ctx context.Context, invoiceID uuid.UUID, eventType string, data interface{}) error
	ProcessPendingDeliveries(ctx context.Context, limit int) (int, error)
	ListDeliveries(ctx context.Context, limit, offset int) ([]model.WebhookDelivery, int64, error)
}

type webhookService struct {
	repo   repository.WebhookRepository
	client *webhookClient.Client
	cfg    *config.Config
}

func NewWebhookService(repo repository.WebhookRepository, cfg *config.Config) WebhookService {
	client := webhookClient.NewClient(cfg.Business.WebhookTimeoutSeconds, cfg.App.Env == "production")
	return &webhookService{
		repo:   repo,
		client: client,
		cfg:    cfg,
	}
}

func (s *webhookService) RegisterEndpoint(ctx context.Context, targetURL, events string) (*model.WebhookEndpoint, string, error) {
	if events == "" {
		events = "payment.success"
	}

	secret, err := crypto.GenerateRandomHex(32)
	if err != nil {
		return nil, "", err
	}

	endpoint := &model.WebhookEndpoint{
		ID:        uuid.New(),
		URL:       targetURL,
		Secret:    secret,
		Events:    events,
		IsActive:  true,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}

	if err := s.repo.CreateEndpoint(ctx, endpoint); err != nil {
		return nil, "", err
	}

	return endpoint, secret, nil
}

func (s *webhookService) ListEndpoints(ctx context.Context) ([]model.WebhookEndpoint, error) {
	return s.repo.ListEndpoints(ctx)
}

func (s *webhookService) DeleteEndpoint(ctx context.Context, id uuid.UUID) error {
	return s.repo.DeleteEndpoint(ctx, id)
}

func (s *webhookService) EnqueueInvoiceEvent(ctx context.Context, invoiceID uuid.UUID, eventType string, data interface{}) error {
	endpoints, err := s.repo.GetActiveEndpoints(ctx)
	if err != nil || len(endpoints) == 0 {
		return nil
	}

	eventID := fmt.Sprintf("evt_%s", uuid.New().String())
	envelope := map[string]interface{}{
		"id":         eventID,
		"type":       eventType,
		"created_at": time.Now().UTC().Format(time.RFC3339),
		"data":       data,
	}

	payloadBytes, err := json.Marshal(envelope)
	if err != nil {
		return err
	}
	payloadStr := string(payloadBytes)

	for _, ep := range endpoints {
		// Check event filter
		if ep.Events != "all" && !strings.Contains(ep.Events, eventType) {
			continue
		}

		delivery := &model.WebhookDelivery{
			ID:            uuid.New(),
			EventID:       eventID,
			EventType:     eventType,
			EndpointID:    ep.ID,
			InvoiceID:     invoiceID,
			Payload:       payloadStr,
			Status:        model.DeliveryStatusPending,
			AttemptCount:  0,
			NextAttemptAt: time.Now().UTC(),
			CreatedAt:     time.Now().UTC(),
			UpdatedAt:     time.Now().UTC(),
		}

		if err := s.repo.CreateDelivery(ctx, delivery); err != nil {
			log.Printf("[Webhook] Failed to enqueue delivery: %v\n", err)
		}
	}

	return nil
}

func (s *webhookService) ProcessPendingDeliveries(ctx context.Context, limit int) (int, error) {
	deliveries, err := s.repo.GetPendingDeliveries(ctx, limit)
	if err != nil {
		return 0, err
	}

	processed := 0
	for _, del := range deliveries {
		processed++
		del.AttemptCount++
		now := time.Now().UTC()
		del.UpdatedAt = now

		status, sendErr := s.client.Send(ctx, del.Endpoint.URL, del.EventType, del.Endpoint.Secret, del.Payload)
		del.LastHTTPStatus = &status

		if sendErr == nil && status >= 200 && status < 300 {
			del.Status = model.DeliveryStatusSuccess
			del.DeliveredAt = &now
			del.LastError = nil
		} else {
			errMsg := ""
			if sendErr != nil {
				errMsg = sendErr.Error()
			} else {
				errMsg = fmt.Sprintf("HTTP status %d", status)
			}
			del.LastError = &errMsg

			if del.AttemptCount >= s.cfg.Business.WebhookMaxRetries {
				del.Status = model.DeliveryStatusDead
			} else {
				del.Status = model.DeliveryStatusRetry
				del.NextAttemptAt = s.calculateNextRetry(del.AttemptCount)
			}
		}

		if err := s.repo.UpdateDelivery(ctx, &del); err != nil {
			log.Printf("[Webhook] Failed to update delivery %s: %v\n", del.ID, err)
		}
	}

	return processed, nil
}

func (s *webhookService) calculateNextRetry(attempt int) time.Time {
	// Backoff intervals: 30s, 2m, 10m, 30m, 2h
	var backoff time.Duration
	switch attempt {
	case 1:
		backoff = 30 * time.Second
	case 2:
		backoff = 2 * time.Minute
	case 3:
		backoff = 10 * time.Minute
	case 4:
		backoff = 30 * time.Minute
	default:
		backoff = 2 * time.Hour
	}
	return time.Now().UTC().Add(backoff)
}

func (s *webhookService) ListDeliveries(ctx context.Context, limit, offset int) ([]model.WebhookDelivery, int64, error) {
	return s.repo.ListDeliveries(ctx, limit, offset)
}
