package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"qris-automation-backend/internal/modules/invoice/model"
)

type InvoiceRepository interface {
	CreateInvoice(ctx context.Context, invoice *model.Invoice) error
	GetByID(ctx context.Context, id uuid.UUID) (*model.Invoice, error)
	GetByInvoiceNumber(ctx context.Context, number string) (*model.Invoice, error)
	GetByIdempotencyKey(ctx context.Context, key string) (*model.Invoice, error)
	FindActiveUniqueCodesForAmount(ctx context.Context, qrisProfileID uuid.UUID, baseAmount int64) ([]int, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status model.InvoiceStatus) error
	ListInvoices(ctx context.Context, status *model.InvoiceStatus, limit, offset int) ([]model.Invoice, int64, error)
	GetExpiredPendingInvoices(ctx context.Context, limit int) ([]model.Invoice, error)
	MarkExpired(ctx context.Context, id uuid.UUID) error

	// Idempotency helper
	GetIdempotencyRecord(ctx context.Context, key, scope string) (*model.IdempotencyRecord, error)
	SaveIdempotencyRecord(ctx context.Context, record *model.IdempotencyRecord) error
}

type invoiceRepo struct {
	db *gorm.DB
}

func NewInvoiceRepository(db *gorm.DB) InvoiceRepository {
	return &invoiceRepo{db: db}
}

func (r *invoiceRepo) CreateInvoice(ctx context.Context, invoice *model.Invoice) error {
	return r.db.WithContext(ctx).Create(invoice).Error
}

func (r *invoiceRepo) GetByID(ctx context.Context, id uuid.UUID) (*model.Invoice, error) {
	var inv model.Invoice
	if err := r.db.WithContext(ctx).Preload("QRISProfile").Where("id = ?", id).First(&inv).Error; err != nil {
		return nil, err
	}
	return &inv, nil
}

func (r *invoiceRepo) GetByInvoiceNumber(ctx context.Context, number string) (*model.Invoice, error) {
	var inv model.Invoice
	if err := r.db.WithContext(ctx).Preload("QRISProfile").Where("invoice_number = ?", number).First(&inv).Error; err != nil {
		return nil, err
	}
	return &inv, nil
}

func (r *invoiceRepo) GetByIdempotencyKey(ctx context.Context, key string) (*model.Invoice, error) {
	var inv model.Invoice
	if err := r.db.WithContext(ctx).Where("idempotency_key = ?", key).First(&inv).Error; err != nil {
		return nil, err
	}
	return &inv, nil
}

func (r *invoiceRepo) FindActiveUniqueCodesForAmount(ctx context.Context, qrisProfileID uuid.UUID, baseAmount int64) ([]int, error) {
	var codes []int
	now := time.Now().UTC()
	err := r.db.WithContext(ctx).Model(&model.Invoice{}).
		Where("qris_profile_id = ? AND base_amount = ? AND status = ? AND expired_at > ?",
			qrisProfileID, baseAmount, model.InvoiceStatusPending, now).
		Pluck("unique_code", &codes).Error
	if err != nil {
		return nil, err
	}
	return codes, nil
}

func (r *invoiceRepo) UpdateStatus(ctx context.Context, id uuid.UUID, status model.InvoiceStatus) error {
	return r.db.WithContext(ctx).Model(&model.Invoice{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":     status,
			"updated_at": time.Now().UTC(),
		}).Error
}

func (r *invoiceRepo) ListInvoices(ctx context.Context, status *model.InvoiceStatus, limit, offset int) ([]model.Invoice, int64, error) {
	query := r.db.WithContext(ctx).Model(&model.Invoice{}).Preload("QRISProfile")
	if status != nil && *status != "" {
		query = query.Where("status = ?", *status)
	}

	var count int64
	if err := query.Count(&count).Error; err != nil {
		return nil, 0, err
	}

	if limit <= 0 {
		limit = 20
	}

	var list []model.Invoice
	if err := query.Order("created_at desc").Limit(limit).Offset(offset).Find(&list).Error; err != nil {
		return nil, 0, err
	}

	return list, count, nil
}

func (r *invoiceRepo) GetExpiredPendingInvoices(ctx context.Context, limit int) ([]model.Invoice, error) {
	var list []model.Invoice
	now := time.Now().UTC()
	err := r.db.WithContext(ctx).
		Where("status = ? AND expired_at <= ?", model.InvoiceStatusPending, now).
		Limit(limit).
		Find(&list).Error
	return list, err
}

func (r *invoiceRepo) MarkExpired(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Model(&model.Invoice{}).
		Where("id = ? AND status = ?", id, model.InvoiceStatusPending).
		Updates(map[string]interface{}{
			"status":     model.InvoiceStatusExpired,
			"updated_at": time.Now().UTC(),
		}).Error
}

func (r *invoiceRepo) GetIdempotencyRecord(ctx context.Context, key, scope string) (*model.IdempotencyRecord, error) {
	var rec model.IdempotencyRecord
	err := r.db.WithContext(ctx).Where("key = ? AND scope = ?", key, scope).First(&rec).Error
	if err != nil {
		return nil, err
	}
	return &rec, nil
}

func (r *invoiceRepo) SaveIdempotencyRecord(ctx context.Context, record *model.IdempotencyRecord) error {
	if record == nil {
		return errors.New("nil record")
	}
	return r.db.WithContext(ctx).Create(record).Error
}
