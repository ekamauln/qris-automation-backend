package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	invoiceModel "qris-automation-backend/internal/modules/invoice/model"
	"qris-automation-backend/internal/modules/payment/model"
)

type PaymentRepository interface {
	CreatePaymentEvent(ctx context.Context, event *model.PaymentEvent) error
	GetEventByID(ctx context.Context, id uuid.UUID) (*model.PaymentEvent, error)
	GetEventByDeviceAndEventID(ctx context.Context, deviceID uuid.UUID, deviceEventID string) (*model.PaymentEvent, error)
	GetPendingEvents(ctx context.Context, limit int) ([]model.PaymentEvent, error)
	UpdateEventStatus(ctx context.Context, id uuid.UUID, status model.EventProcessingStatus) error
	ListEvents(ctx context.Context, status *model.EventProcessingStatus, limit, offset int) ([]model.PaymentEvent, int64, error)

	// Matching atomic operations
	FindCandidateInvoices(ctx context.Context, amount int64, occurredAt time.Time) ([]invoiceModel.Invoice, error)
	FindPastInvoicesByAmount(ctx context.Context, amount int64) ([]invoiceModel.Invoice, error)
	ConfirmMatchAtomically(ctx context.Context, invoiceID, eventID uuid.UUID, occurredAt time.Time, reason string, reviewedBy *uuid.UUID, notes *string) (*invoiceModel.Invoice, error)
	RejectEvent(ctx context.Context, eventID uuid.UUID, reason string, reviewedBy *uuid.UUID) error
	ListMatches(ctx context.Context, limit, offset int) ([]model.PaymentMatch, int64, error)
}

type paymentRepo struct {
	db *gorm.DB
}

func NewPaymentRepository(db *gorm.DB) PaymentRepository {
	return &paymentRepo{db: db}
}

func (r *paymentRepo) CreatePaymentEvent(ctx context.Context, event *model.PaymentEvent) error {
	return r.db.WithContext(ctx).Create(event).Error
}

func (r *paymentRepo) GetEventByID(ctx context.Context, id uuid.UUID) (*model.PaymentEvent, error) {
	var event model.PaymentEvent
	if err := r.db.WithContext(ctx).Preload("Device").Where("id = ?", id).First(&event).Error; err != nil {
		return nil, err
	}
	return &event, nil
}

func (r *paymentRepo) GetEventByDeviceAndEventID(ctx context.Context, deviceID uuid.UUID, deviceEventID string) (*model.PaymentEvent, error) {
	var event model.PaymentEvent
	err := r.db.WithContext(ctx).
		Where("device_id = ? AND device_event_id = ?", deviceID, deviceEventID).
		First(&event).Error
	if err != nil {
		return nil, err
	}
	return &event, nil
}

func (r *paymentRepo) GetPendingEvents(ctx context.Context, limit int) ([]model.PaymentEvent, error) {
	var list []model.PaymentEvent
	err := r.db.WithContext(ctx).
		Where("processing_status = ?", model.ProcessingStatusReceived).
		Order("occurred_at asc").
		Limit(limit).
		Find(&list).Error
	return list, err
}

func (r *paymentRepo) UpdateEventStatus(ctx context.Context, id uuid.UUID, status model.EventProcessingStatus) error {
	return r.db.WithContext(ctx).Model(&model.PaymentEvent{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"processing_status": status,
			"updated_at":        time.Now().UTC(),
		}).Error
}

func (r *paymentRepo) ListEvents(ctx context.Context, status *model.EventProcessingStatus, limit, offset int) ([]model.PaymentEvent, int64, error) {
	query := r.db.WithContext(ctx).Model(&model.PaymentEvent{}).Preload("Device")
	if status != nil && *status != "" {
		query = query.Where("processing_status = ?", *status)
	}

	var count int64
	if err := query.Count(&count).Error; err != nil {
		return nil, 0, err
	}

	if limit <= 0 {
		limit = 20
	}

	var list []model.PaymentEvent
	err := query.Order("occurred_at desc").Limit(limit).Offset(offset).Find(&list).Error
	return list, count, err
}

func (r *paymentRepo) FindCandidateInvoices(ctx context.Context, amount int64, occurredAt time.Time) ([]invoiceModel.Invoice, error) {
	var list []invoiceModel.Invoice
	// Find pending invoices where total_amount matches and occurredAt is within a reasonable window (e.g. before expiry or within grace window)
	err := r.db.WithContext(ctx).
		Where("status = ? AND total_amount = ? AND expired_at >= ?",
			invoiceModel.InvoiceStatusPending, amount, occurredAt).
		Find(&list).Error
	return list, err
}

func (r *paymentRepo) FindPastInvoicesByAmount(ctx context.Context, amount int64) ([]invoiceModel.Invoice, error) {
	var list []invoiceModel.Invoice
	err := r.db.WithContext(ctx).
		Where("status IN (?, ?) AND total_amount = ?",
			invoiceModel.InvoiceStatusExpired, invoiceModel.InvoiceStatusCancelled, amount).
		Order("created_at desc").
		Limit(5).
		Find(&list).Error
	return list, err
}

func (r *paymentRepo) ConfirmMatchAtomically(
	ctx context.Context,
	invoiceID, eventID uuid.UUID,
	occurredAt time.Time,
	reason string,
	reviewedBy *uuid.UUID,
	notes *string,
) (*invoiceModel.Invoice, error) {
	var updatedInvoice invoiceModel.Invoice

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. Lock invoice with FOR UPDATE
		var inv invoiceModel.Invoice
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", invoiceID).First(&inv).Error; err != nil {
			return fmt.Errorf("invoice not found: %w", err)
		}

		if inv.Status != invoiceModel.InvoiceStatusPending && inv.Status != invoiceModel.InvoiceStatusLatePaymentReview {
			return errors.New("invoice is not in an eligible state for payment confirmation")
		}

		// 2. Lock event with FOR UPDATE
		var evt model.PaymentEvent
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", eventID).First(&evt).Error; err != nil {
			return fmt.Errorf("event not found: %w", err)
		}

		// 3. Update invoice
		now := time.Now().UTC()
		invUpdates := map[string]interface{}{
			"status":        invoiceModel.InvoiceStatusPaid,
			"paid_at":       &occurredAt,
			"paid_event_id": &eventID,
			"updated_at":    now,
		}
		if err := tx.Model(&invoiceModel.Invoice{}).Where("id = ?", inv.ID).Updates(invUpdates).Error; err != nil {
			return err
		}

		// 4. Update event
		if err := tx.Model(&model.PaymentEvent{}).Where("id = ?", evt.ID).Updates(map[string]interface{}{
			"processing_status": model.ProcessingStatusMatched,
			"updated_at":        now,
		}).Error; err != nil {
			return err
		}

		// 5. Create PaymentMatch record
		matchStatus := model.MatchStatusMatched
		if reviewedBy != nil {
			matchStatus = model.MatchStatusManuallyConfirmed
		}

		pm := &model.PaymentMatch{
			ID:             uuid.New(),
			InvoiceID:      inv.ID,
			PaymentEventID: evt.ID,
			MatchStatus:    matchStatus,
			MatchReason:    reason,
			MatchedAt:      now,
			ReviewedBy:     reviewedBy,
			ReviewedAt:     &now,
			ReviewNotes:    notes,
			CreatedAt:      now,
			UpdatedAt:      now,
		}
		if err := tx.Create(pm).Error; err != nil {
			return err
		}

		// Fetch updated invoice with profile
		if err := tx.Preload("QRISProfile").Where("id = ?", inv.ID).First(&updatedInvoice).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return &updatedInvoice, nil
}

func (r *paymentRepo) RejectEvent(ctx context.Context, eventID uuid.UUID, reason string, reviewedBy *uuid.UUID) error {
	now := time.Now().UTC()
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.PaymentEvent{}).Where("id = ?", eventID).Updates(map[string]interface{}{
			"processing_status": model.ProcessingStatusRejected,
			"updated_at":        now,
		}).Error; err != nil {
			return err
		}

		pm := &model.PaymentMatch{
			ID:             uuid.New(),
			PaymentEventID: eventID,
			MatchStatus:    model.MatchStatusRejected,
			MatchReason:    reason,
			MatchedAt:      now,
			ReviewedBy:     reviewedBy,
			ReviewedAt:     &now,
			CreatedAt:      now,
			UpdatedAt:      now,
		}
		return tx.Create(pm).Error
	})
}

func (r *paymentRepo) ListMatches(ctx context.Context, limit, offset int) ([]model.PaymentMatch, int64, error) {
	var count int64
	query := r.db.WithContext(ctx).Model(&model.PaymentMatch{})
	if err := query.Count(&count).Error; err != nil {
		return nil, 0, err
	}

	if limit <= 0 {
		limit = 20
	}

	var list []model.PaymentMatch
	err := query.Preload("PaymentEvent").Order("matched_at desc").Limit(limit).Offset(offset).Find(&list).Error
	return list, count, err
}
