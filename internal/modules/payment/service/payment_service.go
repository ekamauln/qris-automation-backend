package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"

	invoiceModel "qris-automation-backend/internal/modules/invoice/model"
	"qris-automation-backend/internal/modules/payment/model"
	"qris-automation-backend/internal/modules/payment/repository"
	webhookService "qris-automation-backend/internal/modules/webhook/service"
)

type IngestEventInput struct {
	DeviceID             uuid.UUID `json:"device_id"`
	DeviceEventID        string    `json:"device_event_id"`
	SourcePackage        string    `json:"source_package"`
	EventType            string    `json:"event_type"`
	Amount               int64     `json:"amount"`
	Currency             string    `json:"currency"`
	TransactionReference *string   `json:"transaction_reference"`
	OccurredAt           time.Time `json:"occurred_at"`
	ParserID             string    `json:"parser_id"`
	ParserVersion        string    `json:"parser_version"`
	Confidence           float64   `json:"confidence"`
	RawMetadata          string    `json:"raw_metadata"`
}

type PaymentService interface {
	IngestEvent(ctx context.Context, input IngestEventInput) (*model.PaymentEvent, bool, error)
	ProcessPendingEvents(ctx context.Context, limit int) (int, error)
	ManualReview(ctx context.Context, eventID uuid.UUID, invoiceID *uuid.UUID, action string, reason string, reviewerID *uuid.UUID, notes *string) error
	ListEvents(ctx context.Context, status *model.EventProcessingStatus, limit, offset int) ([]model.PaymentEvent, int64, error)
	GetEvent(ctx context.Context, id uuid.UUID) (*model.PaymentEvent, error)
}

type paymentService struct {
	repo       repository.PaymentRepository
	webhookSvc webhookService.WebhookService
}

func NewPaymentService(repo repository.PaymentRepository, webhookSvc webhookService.WebhookService) PaymentService {
	return &paymentService{
		repo:       repo,
		webhookSvc: webhookSvc,
	}
}

func (s *paymentService) IngestEvent(ctx context.Context, input IngestEventInput) (*model.PaymentEvent, bool, error) {
	if input.Amount <= 0 {
		return nil, false, errors.New("amount must be greater than zero")
	}

	// 1. Check deduplication
	existing, err := s.repo.GetEventByDeviceAndEventID(ctx, input.DeviceID, input.DeviceEventID)
	if err == nil && existing != nil {
		return existing, true, nil // duplicate event
	}

	// 2. Compute payload hash
	hashBytes := sha256.Sum256(fmt.Appendf(nil, "%s:%d:%s:%s", input.SourcePackage, input.Amount, input.OccurredAt.Format(time.RFC3339), input.DeviceEventID))
	payloadHash := hex.EncodeToString(hashBytes[:])

	now := time.Now().UTC()
	currency := input.Currency
	if currency == "" {
		currency = "IDR"
	}
	eventType := input.EventType
	if eventType == "" {
		eventType = "PAYMENT_IN"
	}

	event := &model.PaymentEvent{
		ID:                   uuid.New(),
		DeviceID:             input.DeviceID,
		DeviceEventID:        input.DeviceEventID,
		SourcePackage:        input.SourcePackage,
		EventType:            eventType,
		Amount:               input.Amount,
		Currency:             currency,
		TransactionReference: input.TransactionReference,
		OccurredAt:           input.OccurredAt,
		ReceivedAt:           now,
		ParserID:             input.ParserID,
		ParserVersion:        input.ParserVersion,
		Confidence:           input.Confidence,
		ProcessingStatus:     model.ProcessingStatusReceived,
		PayloadHash:          payloadHash,
		RedactedMetadata:     input.RawMetadata,
		CreatedAt:            now,
		UpdatedAt:            now,
	}

	if err := s.repo.CreatePaymentEvent(ctx, event); err != nil {
		return nil, false, fmt.Errorf("failed to save payment event: %w", err)
	}

	// 3. Trigger immediate matching attempt
	go func(evtID uuid.UUID) {
		bgCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = s.matchSingleEvent(bgCtx, evtID)
	}(event.ID)

	return event, false, nil
}

func (s *paymentService) ProcessPendingEvents(ctx context.Context, limit int) (int, error) {
	events, err := s.repo.GetPendingEvents(ctx, limit)
	if err != nil {
		return 0, err
	}

	processed := 0
	for _, evt := range events {
		if err := s.matchSingleEvent(ctx, evt.ID); err == nil {
			processed++
		}
	}

	return processed, nil
}

func (s *paymentService) matchSingleEvent(ctx context.Context, eventID uuid.UUID) error {
	event, err := s.repo.GetEventByID(ctx, eventID)
	if err != nil {
		return err
	}

	if event.ProcessingStatus != model.ProcessingStatusReceived {
		return nil // already processed
	}

	// 1. Find candidates
	candidates, err := s.repo.FindCandidateInvoices(ctx, event.Amount, event.OccurredAt)
	if err != nil {
		return err
	}

	// 2. Evaluate matching
	switch len(candidates) {
	case 1:
		// Exactly 1 candidate: Auto-match
		candidate := candidates[0]
		reason := fmt.Sprintf("Auto-matched exact amount %d IDR", event.Amount)
		updatedInv, err := s.repo.ConfirmMatchAtomically(ctx, candidate.ID, event.ID, event.OccurredAt, reason, nil, nil)
		if err != nil {
			log.Printf("[Payment] Failed to confirm match atomically: %v\n", err)
			return err
		}

		// Trigger webhook
		s.triggerPaymentSuccessWebhook(ctx, updatedInv, event)
		return nil

	case 0:
		// Check for late payments (expired or cancelled)
		pastInvoices, err := s.repo.FindPastInvoicesByAmount(ctx, event.Amount)
		if err == nil && len(pastInvoices) > 0 {
			_ = s.repo.UpdateEventStatus(ctx, event.ID, model.ProcessingStatusLatePaymentReview)
			return nil
		}
		_ = s.repo.UpdateEventStatus(ctx, event.ID, model.ProcessingStatusUnmatched)
		return nil

	default:
		// Multiple candidates (>1): Ambiguous
		_ = s.repo.UpdateEventStatus(ctx, event.ID, model.ProcessingStatusAmbiguous)
		return nil
	}
}

func (s *paymentService) ManualReview(
	ctx context.Context,
	eventID uuid.UUID,
	invoiceID *uuid.UUID,
	action string,
	reason string,
	reviewerID *uuid.UUID,
	notes *string,
) error {
	event, err := s.repo.GetEventByID(ctx, eventID)
	if err != nil {
		return fmt.Errorf("event not found: %w", err)
	}

	if action == "REJECT" {
		return s.repo.RejectEvent(ctx, eventID, reason, reviewerID)
	}

	if action == "CONFIRM" {
		if invoiceID == nil {
			return errors.New("invoice_id is required for confirmation")
		}

		updatedInv, err := s.repo.ConfirmMatchAtomically(ctx, *invoiceID, event.ID, event.OccurredAt, reason, reviewerID, notes)
		if err != nil {
			return err
		}

		s.triggerPaymentSuccessWebhook(ctx, updatedInv, event)
		return nil
	}

	return errors.New("invalid review action, must be CONFIRM or REJECT")
}

func (s *paymentService) triggerPaymentSuccessWebhook(ctx context.Context, inv *invoiceModel.Invoice, evt *model.PaymentEvent) {
	payload := map[string]interface{}{
		"invoice_id":     inv.ID,
		"invoice_number": inv.InvoiceNumber,
		"external_id":    inv.ExternalID,
		"base_amount":    inv.BaseAmount,
		"unique_code":    inv.UniqueCode,
		"total_amount":   inv.TotalAmount,
		"paid_amount":    evt.Amount,
		"currency":       inv.Currency,
		"status":         inv.Status,
		"paid_at":        inv.PaidAt,
		"payment_event": map[string]interface{}{
			"id":             evt.ID,
			"source_package": evt.SourcePackage,
			"occurred_at":    evt.OccurredAt,
			"confidence":     evt.Confidence,
		},
	}

	_ = s.webhookSvc.EnqueueInvoiceEvent(ctx, inv.ID, "payment.success", payload)
}

func (s *paymentService) ListEvents(ctx context.Context, status *model.EventProcessingStatus, limit, offset int) ([]model.PaymentEvent, int64, error) {
	return s.repo.ListEvents(ctx, status, limit, offset)
}

func (s *paymentService) GetEvent(ctx context.Context, id uuid.UUID) (*model.PaymentEvent, error) {
	return s.repo.GetEventByID(ctx, id)
}
