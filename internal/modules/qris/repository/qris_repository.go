package repository

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"qris-automation-backend/internal/modules/qris/model"
)

type QRISRepository interface {
	Create(ctx context.Context, profile *model.QRISProfile) error
	GetByID(ctx context.Context, id uuid.UUID) (*model.QRISProfile, error)
	GetActive(ctx context.Context) (*model.QRISProfile, error)
	List(ctx context.Context) ([]model.QRISProfile, error)
	SetActive(ctx context.Context, id uuid.UUID) error
}

type qrisRepo struct {
	db *gorm.DB
}

func NewQRISRepository(db *gorm.DB) QRISRepository {
	return &qrisRepo{db: db}
}

func (r *qrisRepo) Create(ctx context.Context, profile *model.QRISProfile) error {
	return r.db.WithContext(ctx).Create(profile).Error
}

func (r *qrisRepo) GetByID(ctx context.Context, id uuid.UUID) (*model.QRISProfile, error) {
	var profile model.QRISProfile
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&profile).Error; err != nil {
		return nil, err
	}
	return &profile, nil
}

func (r *qrisRepo) GetActive(ctx context.Context) (*model.QRISProfile, error) {
	var profile model.QRISProfile
	if err := r.db.WithContext(ctx).Where("is_active = ?", true).Order("updated_at desc").First(&profile).Error; err != nil {
		return nil, err
	}
	return &profile, nil
}

func (r *qrisRepo) List(ctx context.Context) ([]model.QRISProfile, error) {
	var list []model.QRISProfile
	if err := r.db.WithContext(ctx).Order("created_at desc").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *qrisRepo) SetActive(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Deactivate all
		if err := tx.Model(&model.QRISProfile{}).Where("1 = 1").Update("is_active", false).Error; err != nil {
			return err
		}
		// Activate selected
		return tx.Model(&model.QRISProfile{}).Where("id = ?", id).Update("is_active", true).Error
	})
}
