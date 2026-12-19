package service

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"time"

	"github.com/google/uuid"

	"qris-automation-backend/internal/config"
	"qris-automation-backend/internal/modules/invoice/model"
	"qris-automation-backend/internal/modules/invoice/repository"
	qrisRepo "qris-automation-backend/internal/modules/qris/repository"
)

var (
	ErrNoActiveQRISProfile       = errors.New("no active QRIS profile available")
	ErrNoUniqueAmountAvailable   = errors.New("no unique payment amount is currently available")
	ErrInvalidInvoiceAmount      = errors.New("amount must be greater than zero")
	ErrInvoiceNotFound           = errors.New("invoice not found")
	ErrInvoiceCannotBeCancelled  = errors.New("invoice cannot be cancelled in its current state")
)

type CreateInvoiceInput struct {
	ExternalID     string
	Amount         int64
	Description    string
	ExpiresInSec   int
	IdempotencyKey string
}

type InvoiceService interface {
	CreateInvoice(ctx context.Context, input CreateInvoiceInput) (*model.Invoice, error)
	GetInvoice(ctx context.Context, idOrNumber string) (*model.Invoice, error)
	CancelInvoice(ctx context.Context, idOrNumber string) (*model.Invoice, error)
	ListInvoices(ctx context.Context, status *model.InvoiceStatus, limit, offset int) ([]model.Invoice, int64, error)
	GetExpiredPendingInvoices(ctx context.Context, limit int) ([]model.Invoice, error)
	ExpireInvoice(ctx context.Context, id uuid.UUID) error
}

type invoiceService struct {
	repo     repository.InvoiceRepository
	qrisRepo qrisRepo.QRISRepository
	cfg      *config.Config
}

func NewInvoiceService(repo repository.InvoiceRepository, qrisRepo qrisRepo.QRISRepository, cfg *config.Config) InvoiceService {
	return &invoiceService{
		repo:     repo,
		qrisRepo: qrisRepo,
		cfg:      cfg,
	}
}

func (s *invoiceService) CreateInvoice(ctx context.Context, input CreateInvoiceInput) (*model.Invoice, error) {
	if input.Amount <= 0 {
		return nil, ErrInvalidInvoiceAmount
	}

	// 1. Check idempotency
	if input.IdempotencyKey != "" {
		existing, err := s.repo.GetByIdempotencyKey(ctx, input.IdempotencyKey)
		if err == nil && existing != nil {
			return existing, nil
		}
	}

	// 2. Select active QRIS profile
	qrisProfile, err := s.qrisRepo.GetActive(ctx)
	if err != nil || qrisProfile == nil {
		return nil, ErrNoActiveQRISProfile
	}

	// 3. Allocate unique code
	uniqueCode, err := s.allocateUniqueCode(ctx, qrisProfile.ID, input.Amount)
	if err != nil {
		return nil, err
	}

	totalAmount := input.Amount + int64(uniqueCode)

	// 4. Expiry time calculation
	expiresIn := input.ExpiresInSec
	if expiresIn <= 0 {
		expiresIn = s.cfg.Business.DefaultInvoiceExpirySeconds
	}
	expiredAt := time.Now().UTC().Add(time.Duration(expiresIn) * time.Second)

	// 5. Generate invoice number
	invNum := s.generateInvoiceNumber()

	qrImageURL := fmt.Sprintf("%s/qris/image/%s", s.cfg.App.BaseURL, qrisProfile.ImagePath)

	invoice := &model.Invoice{
		ID:             uuid.New(),
		InvoiceNumber:  invNum,
		ExternalID:     input.ExternalID,
		QRISProfileID:  qrisProfile.ID,
		BaseAmount:     input.Amount,
		UniqueCode:     uniqueCode,
		TotalAmount:    totalAmount,
		Currency:       "IDR",
		Description:    input.Description,
		Status:         model.InvoiceStatusPending,
		QRImageUrl:     qrImageURL,
		ExpiredAt:      expiredAt,
		IdempotencyKey: input.IdempotencyKey,
		CreatedAt:      time.Now().UTC(),
		UpdatedAt:      time.Now().UTC(),
	}

	if err := s.repo.CreateInvoice(ctx, invoice); err != nil {
		return nil, fmt.Errorf("failed to save invoice: %w", err)
	}

	invoice.QRISProfile = *qrisProfile
	return invoice, nil
}

func (s *invoiceService) allocateUniqueCode(ctx context.Context, qrisProfileID uuid.UUID, baseAmount int64) (int, error) {
	minCode := s.cfg.Business.UniqueCodeMin
	maxCode := s.cfg.Business.UniqueCodeMax
	if minCode <= 0 {
		minCode = 1
	}
	if maxCode <= minCode {
		maxCode = 999
	}

	usedCodesList, err := s.repo.FindActiveUniqueCodesForAmount(ctx, qrisProfileID, baseAmount)
	if err != nil {
		return 0, err
	}

	usedMap := make(map[int]bool, len(usedCodesList))
	for _, c := range usedCodesList {
		usedMap[c] = true
	}

	// Collect all available codes
	totalPossible := maxCode - minCode + 1
	if len(usedMap) >= totalPossible {
		return 0, ErrNoUniqueAmountAvailable
	}

	var available []int
	for c := minCode; c <= maxCode; c++ {
		if !usedMap[c] {
			available = append(available, c)
		}
	}

	if len(available) == 0 {
		return 0, ErrNoUniqueAmountAvailable
	}

	// Pick a random available code to avoid predictability
	rndIdxBig, err := rand.Int(rand.Reader, big.NewInt(int64(len(available))))
	if err != nil {
		return available[0], nil
	}

	return available[rndIdxBig.Int64()], nil
}

func (s *invoiceService) generateInvoiceNumber() string {
	dateStr := time.Now().UTC().Format("20060102")
	rndBig, _ := rand.Int(rand.Reader, big.NewInt(90000))
	rndNum := rndBig.Int64() + 10000
	return fmt.Sprintf("INV-%s-%d", dateStr, rndNum)
}

func (s *invoiceService) GetInvoice(ctx context.Context, idOrNumber string) (*model.Invoice, error) {
	if parsedUUID, err := uuid.Parse(idOrNumber); err == nil {
		inv, err := s.repo.GetByID(ctx, parsedUUID)
		if err == nil {
			return inv, nil
		}
	}
	inv, err := s.repo.GetByInvoiceNumber(ctx, idOrNumber)
	if err != nil {
		return nil, ErrInvoiceNotFound
	}
	return inv, nil
}

func (s *invoiceService) CancelInvoice(ctx context.Context, idOrNumber string) (*model.Invoice, error) {
	inv, err := s.GetInvoice(ctx, idOrNumber)
	if err != nil {
		return nil, err
	}

	if inv.Status != model.InvoiceStatusPending {
		return nil, ErrInvoiceCannotBeCancelled
	}

	if err := s.repo.UpdateStatus(ctx, inv.ID, model.InvoiceStatusCancelled); err != nil {
		return nil, err
	}

	inv.Status = model.InvoiceStatusCancelled
	return inv, nil
}

func (s *invoiceService) ListInvoices(ctx context.Context, status *model.InvoiceStatus, limit, offset int) ([]model.Invoice, int64, error) {
	return s.repo.ListInvoices(ctx, status, limit, offset)
}

func (s *invoiceService) GetExpiredPendingInvoices(ctx context.Context, limit int) ([]model.Invoice, error) {
	return s.repo.GetExpiredPendingInvoices(ctx, limit)
}

func (s *invoiceService) ExpireInvoice(ctx context.Context, id uuid.UUID) error {
	return s.repo.MarkExpired(ctx, id)
}
