package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"qris-automation-backend/internal/modules/device/model"
)

type DeviceRepository interface {
	CreatePairingCode(ctx context.Context, code *model.DevicePairingCode) error
	FindValidPairingCode(ctx context.Context, code string) (*model.DevicePairingCode, error)
	MarkPairingCodeUsed(ctx context.Context, id uuid.UUID) error

	CreateDevice(ctx context.Context, device *model.AndroidDevice) error
	GetDeviceByID(ctx context.Context, id uuid.UUID) (*model.AndroidDevice, error)
	GetDeviceByTokenHash(ctx context.Context, hash string) (*model.AndroidDevice, error)
	UpdateHeartbeat(ctx context.Context, id uuid.UUID, appVersion string, notifAccess bool) error
	UpdateStatus(ctx context.Context, id uuid.UUID, status model.DeviceStatus) error
	ListDevices(ctx context.Context) ([]model.AndroidDevice, error)
}

type deviceRepo struct {
	db *gorm.DB
}

func NewDeviceRepository(db *gorm.DB) DeviceRepository {
	return &deviceRepo{db: db}
}

func (r *deviceRepo) CreatePairingCode(ctx context.Context, code *model.DevicePairingCode) error {
	return r.db.WithContext(ctx).Create(code).Error
}

func (r *deviceRepo) FindValidPairingCode(ctx context.Context, code string) (*model.DevicePairingCode, error) {
	var pairing model.DevicePairingCode
	now := time.Now().UTC()
	err := r.db.WithContext(ctx).
		Where("code = ? AND used_at IS NULL AND expires_at > ?", code, now).
		First(&pairing).Error
	if err != nil {
		return nil, err
	}
	return &pairing, nil
}

func (r *deviceRepo) MarkPairingCodeUsed(ctx context.Context, id uuid.UUID) error {
	now := time.Now().UTC()
	return r.db.WithContext(ctx).Model(&model.DevicePairingCode{}).
		Where("id = ?", id).
		Update("used_at", &now).Error
}

func (r *deviceRepo) CreateDevice(ctx context.Context, device *model.AndroidDevice) error {
	return r.db.WithContext(ctx).Create(device).Error
}

func (r *deviceRepo) GetDeviceByID(ctx context.Context, id uuid.UUID) (*model.AndroidDevice, error) {
	var device model.AndroidDevice
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&device).Error; err != nil {
		return nil, err
	}
	return &device, nil
}

func (r *deviceRepo) GetDeviceByTokenHash(ctx context.Context, hash string) (*model.AndroidDevice, error) {
	var device model.AndroidDevice
	if err := r.db.WithContext(ctx).Where("device_token_hash = ?", hash).First(&device).Error; err != nil {
		return nil, err
	}
	return &device, nil
}

func (r *deviceRepo) UpdateHeartbeat(ctx context.Context, id uuid.UUID, appVersion string, notifAccess bool) error {
	updates := map[string]interface{}{
		"last_seen_at":                time.Now().UTC(),
		"notification_access_enabled": notifAccess,
		"status":                      model.DeviceStatusActive,
	}
	if appVersion != "" {
		updates["app_version"] = appVersion
	}
	return r.db.WithContext(ctx).Model(&model.AndroidDevice{}).Where("id = ?", id).Updates(updates).Error
}

func (r *deviceRepo) UpdateStatus(ctx context.Context, id uuid.UUID, status model.DeviceStatus) error {
	updates := map[string]interface{}{
		"status": status,
	}
	if status == model.DeviceStatusRevoked {
		now := time.Now().UTC()
		updates["revoked_at"] = &now
	}
	return r.db.WithContext(ctx).Model(&model.AndroidDevice{}).Where("id = ?", id).Updates(updates).Error
}

func (r *deviceRepo) ListDevices(ctx context.Context) ([]model.AndroidDevice, error) {
	var list []model.AndroidDevice
	if err := r.db.WithContext(ctx).Order("created_at desc").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}
