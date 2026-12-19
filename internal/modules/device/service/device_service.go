package service

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"time"

	"github.com/google/uuid"

	"qris-automation-backend/internal/modules/device/model"
	"qris-automation-backend/internal/modules/device/repository"
	"qris-automation-backend/internal/platform/crypto"
)

type DeviceService interface {
	GeneratePairingCode(ctx context.Context, deviceName string) (*model.DevicePairingCode, error)
	PairDevice(ctx context.Context, code, platform, appVersion string) (*PairResult, error)
	RefreshToken(ctx context.Context, deviceID uuid.UUID) (*PairResult, error)
	Heartbeat(ctx context.Context, deviceID uuid.UUID, appVersion string, notifAccess bool) error
	GetConfig(ctx context.Context) (*DeviceConfig, error)
	RevokeDevice(ctx context.Context, deviceID uuid.UUID) error
	ListDevices(ctx context.Context) ([]model.AndroidDevice, error)
}

type PairResult struct {
	DeviceID    uuid.UUID `json:"device_id"`
	DeviceName  string    `json:"device_name"`
	DeviceToken string    `json:"device_token"` // Returned only once!
}

type DeviceConfig struct {
	WhitelistedPackages []string  `json:"whitelisted_packages"`
	HeartbeatIntervalSec int      `json:"heartbeat_interval_sec"`
	ServerTime          time.Time `json:"server_time"`
}

type deviceService struct {
	repo repository.DeviceRepository
}

func NewDeviceService(repo repository.DeviceRepository) DeviceService {
	return &deviceService{repo: repo}
}

func (s *deviceService) GeneratePairingCode(ctx context.Context, deviceName string) (*model.DevicePairingCode, error) {
	// Generate random 6-digit numeric pairing code
	n, err := rand.Int(rand.Reader, big.NewInt(900000))
	if err != nil {
		return nil, err
	}
	codeStr := fmt.Sprintf("%06d", n.Int64()+100000)

	pairing := &model.DevicePairingCode{
		ID:         uuid.New(),
		Code:       codeStr,
		DeviceName: deviceName,
		ExpiresAt:  time.Now().UTC().Add(10 * time.Minute),
		CreatedAt:  time.Now().UTC(),
	}

	if err := s.repo.CreatePairingCode(ctx, pairing); err != nil {
		return nil, fmt.Errorf("failed to create pairing code: %w", err)
	}

	return pairing, nil
}

func (s *deviceService) PairDevice(ctx context.Context, code, platform, appVersion string) (*PairResult, error) {
	pairing, err := s.repo.FindValidPairingCode(ctx, code)
	if err != nil {
		return nil, errors.New("invalid or expired pairing code")
	}

	rawToken, err := crypto.GenerateRandomHex(32)
	if err != nil {
		return nil, fmt.Errorf("failed to generate device token: %w", err)
	}

	tokenHash := crypto.SHA256Hex(rawToken)

	device := &model.AndroidDevice{
		ID:                        uuid.New(),
		Name:                      pairing.DeviceName,
		DeviceTokenHash:           tokenHash,
		Platform:                  platform,
		AppVersion:                appVersion,
		LastSeenAt:                time.Now().UTC(),
		NotificationAccessEnabled: false,
		Status:                    model.DeviceStatusActive,
		CreatedAt:                 time.Now().UTC(),
		UpdatedAt:                 time.Now().UTC(),
	}

	if err := s.repo.CreateDevice(ctx, device); err != nil {
		return nil, fmt.Errorf("failed to register device: %w", err)
	}

	_ = s.repo.MarkPairingCodeUsed(ctx, pairing.ID)

	return &PairResult{
		DeviceID:    device.ID,
		DeviceName:  device.Name,
		DeviceToken: rawToken,
	}, nil
}

func (s *deviceService) RefreshToken(ctx context.Context, deviceID uuid.UUID) (*PairResult, error) {
	device, err := s.repo.GetDeviceByID(ctx, deviceID)
	if err != nil {
		return nil, errors.New("device not found")
	}

	rawToken, err := crypto.GenerateRandomHex(32)
	if err != nil {
		return nil, fmt.Errorf("failed to generate device token: %w", err)
	}

	tokenHash := crypto.SHA256Hex(rawToken)
	device.DeviceTokenHash = tokenHash
	device.UpdatedAt = time.Now().UTC()

	if err := s.repo.CreateDevice(ctx, device); err != nil {
		return nil, err
	}

	return &PairResult{
		DeviceID:    device.ID,
		DeviceName:  device.Name,
		DeviceToken: rawToken,
	}, nil
}

func (s *deviceService) Heartbeat(ctx context.Context, deviceID uuid.UUID, appVersion string, notifAccess bool) error {
	return s.repo.UpdateHeartbeat(ctx, deviceID, appVersion, notifAccess)
}

func (s *deviceService) GetConfig(ctx context.Context) (*DeviceConfig, error) {
	return &DeviceConfig{
		WhitelistedPackages: []string{
			"com.bca",
			"com.bankmandiri.livin",
			"id.co.bri.brimo",
			"com.bni.mbanking",
			"id.dana",
			"com.shopee.id",
			"com.gojek.app",
			"com.ovo.id",
			"com.telkom.linkaja",
		},
		HeartbeatIntervalSec: 60,
		ServerTime:           time.Now().UTC(),
	}, nil
}

func (s *deviceService) RevokeDevice(ctx context.Context, deviceID uuid.UUID) error {
	return s.repo.UpdateStatus(ctx, deviceID, model.DeviceStatusRevoked)
}

func (s *deviceService) ListDevices(ctx context.Context) ([]model.AndroidDevice, error) {
	return s.repo.ListDevices(ctx)
}
