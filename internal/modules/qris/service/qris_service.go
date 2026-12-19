package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"qris-automation-backend/internal/modules/qris/model"
	"qris-automation-backend/internal/modules/qris/repository"
	"qris-automation-backend/internal/platform/storage"
)

type QRISService interface {
	CreateProfile(ctx context.Context, name, merchantLabel, nmid, qrPayload string, imageData []byte, ext string) (*model.QRISProfile, error)
	GetActiveProfile(ctx context.Context) (*model.QRISProfile, error)
	GetProfileByID(ctx context.Context, id uuid.UUID) (*model.QRISProfile, error)
	ListProfiles(ctx context.Context) ([]model.QRISProfile, error)
	SetActiveProfile(ctx context.Context, id uuid.UUID) error
}

type qrisService struct {
	repo    repository.QRISRepository
	storage storage.Storage
}

func NewQRISService(repo repository.QRISRepository, storage storage.Storage) QRISService {
	return &qrisService{
		repo:    repo,
		storage: storage,
	}
}

func (s *qrisService) CreateProfile(ctx context.Context, name, merchantLabel, nmid, qrPayload string, imageData []byte, ext string) (*model.QRISProfile, error) {
	imageFilename := ""
	if len(imageData) > 0 {
		savedName, err := s.storage.SaveQRBytes(imageData, ext)
		if err != nil {
			return nil, fmt.Errorf("failed to save QR image: %w", err)
		}
		imageFilename = savedName
	}

	profile := &model.QRISProfile{
		ID:            uuid.New(),
		Name:          name,
		MerchantLabel: merchantLabel,
		NMID:          nmid,
		QRPayload:     qrPayload,
		ImagePath:     imageFilename,
		IsActive:      true,
		CreatedAt:     time.Now().UTC(),
		UpdatedAt:     time.Now().UTC(),
	}

	if err := s.repo.Create(ctx, profile); err != nil {
		return nil, fmt.Errorf("failed to save profile: %w", err)
	}

	// Auto set as active
	_ = s.repo.SetActive(ctx, profile.ID)

	return profile, nil
}

func (s *qrisService) GetActiveProfile(ctx context.Context) (*model.QRISProfile, error) {
	return s.repo.GetActive(ctx)
}

func (s *qrisService) GetProfileByID(ctx context.Context, id uuid.UUID) (*model.QRISProfile, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *qrisService) ListProfiles(ctx context.Context) ([]model.QRISProfile, error) {
	return s.repo.List(ctx)
}

func (s *qrisService) SetActiveProfile(ctx context.Context, id uuid.UUID) error {
	return s.repo.SetActive(ctx, id)
}
