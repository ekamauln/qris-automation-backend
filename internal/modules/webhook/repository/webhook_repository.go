package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"qris-automation-backend/internal/modules/webhook/model"
)

type WebhookRepository interface {
	CreateEndpoint(ctx context.Context, endpoint *model.WebhookEndpoint) error
	ListEndpoints(ctx context.Context) ([]model.WebhookEndpoint, error)
	GetActiveEndpoints(ctx context.Context) ([]model.WebhookEndpoint, error)
	DeleteEndpoint(ctx context.Context, id uuid.UUID) error

	CreateDelivery(ctx context.Context, delivery *model.WebhookDelivery) error
	GetPendingDeliveries(ctx context.Context, limit int) ([]model.WebhookDelivery, error)
	UpdateDelivery(ctx context.Context, delivery *model.WebhookDelivery) error
	ListDeliveries(ctx context.Context, limit, offset int) ([]model.WebhookDelivery, int64, error)
}

type webhookRepo struct {
	db *gorm.DB
}

func NewWebhookRepository(db *gorm.DB) WebhookRepository {
	return &webhookRepo{db: db}
}

func (r *webhookRepo) CreateEndpoint(ctx context.Context, endpoint *model.WebhookEndpoint) error {
	return r.db.WithContext(ctx).Create(endpoint).Error
}

func (r *webhookRepo) ListEndpoints(ctx context.Context) ([]model.WebhookEndpoint, error) {
	var list []model.WebhookEndpoint
	if err := r.db.WithContext(ctx).Order("created_at desc").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *webhookRepo) GetActiveEndpoints(ctx context.Context) ([]model.WebhookEndpoint, error) {
	var list []model.WebhookEndpoint
	if err := r.db.WithContext(ctx).Where("is_active = ?", true).Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *webhookRepo) DeleteEndpoint(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&model.WebhookEndpoint{}, "id = ?", id).Error
}

func (r *webhookRepo) CreateDelivery(ctx context.Context, delivery *model.WebhookDelivery) error {
	return r.db.WithContext(ctx).Create(delivery).Error
}

func (r *webhookRepo) GetPendingDeliveries(ctx context.Context, limit int) ([]model.WebhookDelivery, error) {
	var list []model.WebhookDelivery
	now := time.Now().UTC()
	err := r.db.WithContext(ctx).
		Preload("Endpoint").
		Where("status IN (?, ?) AND next_attempt_at <= ?",
			model.DeliveryStatusPending, model.DeliveryStatusRetry, now).
		Order("next_attempt_at asc").
		Limit(limit).
		Find(&list).Error
	return list, err
}

func (r *webhookRepo) UpdateDelivery(ctx context.Context, delivery *model.WebhookDelivery) error {
	return r.db.WithContext(ctx).Save(delivery).Error
}

func (r *webhookRepo) ListDeliveries(ctx context.Context, limit, offset int) ([]model.WebhookDelivery, int64, error) {
	var count int64
	query := r.db.WithContext(ctx).Model(&model.WebhookDelivery{})
	if err := query.Count(&count).Error; err != nil {
		return nil, 0, err
	}

	if limit <= 0 {
		limit = 20
	}

	var list []model.WebhookDelivery
	err := query.Preload("Endpoint").Order("created_at desc").Limit(limit).Offset(offset).Find(&list).Error
	return list, count, err
}
