package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"qris-automation-backend/internal/modules/auth/model"
	"qris-automation-backend/internal/modules/auth/repository"
	"qris-automation-backend/internal/platform/crypto"
	"qris-automation-backend/internal/platform/jwt"
)

type AuthService interface {
	Login(ctx context.Context, email, password, ip, userAgent string) (*LoginResult, error)
	Logout(ctx context.Context, tokenHash string) error
	CreateAPIKey(ctx context.Context, name, scope string) (*CreatedAPIKey, error)
	ListAPIKeys(ctx context.Context) ([]model.APIKey, error)
	RevokeAPIKey(ctx context.Context, id uuid.UUID) error
}

type LoginResult struct {
	Token     string      `json:"token"`
	ExpiresAt time.Time   `json:"expires_at"`
	User      *model.User `json:"user"`
}

type CreatedAPIKey struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	PlainKey  string    `json:"api_key"` // Shown only once
	Scope     string    `json:"scope"`
	CreatedAt time.Time `json:"created_at"`
}

type authService struct {
	repo   repository.AuthRepository
	jwtMgr *jwt.TokenManager
}

func NewAuthService(repo repository.AuthRepository, jwtMgr *jwt.TokenManager) AuthService {
	return &authService{
		repo:   repo,
		jwtMgr: jwtMgr,
	}
}

func (s *authService) Login(ctx context.Context, email, password, ip, userAgent string) (*LoginResult, error) {
	user, err := s.repo.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, errors.New("invalid email or password")
	}

	valid, err := crypto.CheckPasswordHash(password, user.PasswordHash)
	if err != nil || !valid {
		return nil, errors.New("invalid email or password")
	}

	tokenDuration := 24 * time.Hour
	token, err := s.jwtMgr.GenerateToken(user.ID, user.Email, user.Role, tokenDuration)
	if err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	tokenHash := crypto.SHA256Hex(token)
	expiresAt := time.Now().UTC().Add(tokenDuration)

	session := &model.Session{
		ID:        uuid.New(),
		UserID:    user.ID,
		TokenHash: tokenHash,
		IPAddress: ip,
		UserAgent: userAgent,
		ExpiresAt: expiresAt,
		CreatedAt: time.Now().UTC(),
	}

	if err := s.repo.CreateSession(ctx, session); err != nil {
		return nil, fmt.Errorf("failed to create session: %w", err)
	}

	return &LoginResult{
		Token:     token,
		ExpiresAt: expiresAt,
		User:      user,
	}, nil
}

func (s *authService) Logout(ctx context.Context, tokenHash string) error {
	return s.repo.RevokeSession(ctx, tokenHash)
}

func (s *authService) CreateAPIKey(ctx context.Context, name, scope string) (*CreatedAPIKey, error) {
	if scope == "" {
		scope = "all"
	}

	randomPart, err := crypto.GenerateRandomHex(24)
	if err != nil {
		return nil, fmt.Errorf("failed to generate key: %w", err)
	}

	plainKey := fmt.Sprintf("csk_live_%s", randomPart)
	keyHash := crypto.SHA256Hex(plainKey)

	apiKey := &model.APIKey{
		ID:        uuid.New(),
		Name:      name,
		KeyPrefix: "csk_live_",
		KeyHash:   keyHash,
		Scope:     scope,
		IsActive:  true,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}

	if err := s.repo.CreateAPIKey(ctx, apiKey); err != nil {
		return nil, fmt.Errorf("failed to save api key: %w", err)
	}

	return &CreatedAPIKey{
		ID:        apiKey.ID,
		Name:      apiKey.Name,
		PlainKey:  plainKey,
		Scope:     apiKey.Scope,
		CreatedAt: apiKey.CreatedAt,
	}, nil
}

func (s *authService) ListAPIKeys(ctx context.Context) ([]model.APIKey, error) {
	return s.repo.ListAPIKeys(ctx)
}

func (s *authService) RevokeAPIKey(ctx context.Context, id uuid.UUID) error {
	return s.repo.RevokeAPIKey(ctx, id)
}
