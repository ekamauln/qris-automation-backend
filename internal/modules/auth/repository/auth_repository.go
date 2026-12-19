package repository

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"qris-automation-backend/internal/modules/auth/model"
)

type AuthRepository interface {
	GetUserByEmail(ctx context.Context, email string) (*model.User, error)
	GetUserByID(ctx context.Context, id uuid.UUID) (*model.User, error)
	CreateSession(ctx context.Context, session *model.Session) error
	RevokeSession(ctx context.Context, tokenHash string) error

	CreateAPIKey(ctx context.Context, apiKey *model.APIKey) error
	GetAPIKeyByHash(ctx context.Context, hash string) (*model.APIKey, error)
	ListAPIKeys(ctx context.Context) ([]model.APIKey, error)
	RevokeAPIKey(ctx context.Context, id uuid.UUID) error
}

type authRepo struct {
	db *gorm.DB
}

func NewAuthRepository(db *gorm.DB) AuthRepository {
	return &authRepo{db: db}
}

func (r *authRepo) GetUserByEmail(ctx context.Context, email string) (*model.User, error) {
	var user model.User
	if err := r.db.WithContext(ctx).Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *authRepo) GetUserByID(ctx context.Context, id uuid.UUID) (*model.User, error) {
	var user model.User
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *authRepo) CreateSession(ctx context.Context, session *model.Session) error {
	return r.db.WithContext(ctx).Create(session).Error
}

func (r *authRepo) RevokeSession(ctx context.Context, tokenHash string) error {
	return r.db.WithContext(ctx).Model(&model.Session{}).
		Where("token_hash = ?", tokenHash).
		Update("revoked_at", gorm.Expr("NOW()")).Error
}

func (r *authRepo) CreateAPIKey(ctx context.Context, apiKey *model.APIKey) error {
	return r.db.WithContext(ctx).Create(apiKey).Error
}

func (r *authRepo) GetAPIKeyByHash(ctx context.Context, hash string) (*model.APIKey, error) {
	var apiKey model.APIKey
	if err := r.db.WithContext(ctx).Where("key_hash = ? AND is_active = ?", hash, true).First(&apiKey).Error; err != nil {
		return nil, err
	}
	return &apiKey, nil
}

func (r *authRepo) ListAPIKeys(ctx context.Context) ([]model.APIKey, error) {
	var list []model.APIKey
	if err := r.db.WithContext(ctx).Order("created_at desc").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *authRepo) RevokeAPIKey(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Model(&model.APIKey{}).
		Where("id = ?", id).
		Update("is_active", false).Error
}
