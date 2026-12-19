package database

import (
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"qris-automation-backend/internal/config"
	auditModel "qris-automation-backend/internal/modules/audit/model"
	authModel "qris-automation-backend/internal/modules/auth/model"
	deviceModel "qris-automation-backend/internal/modules/device/model"
	invoiceModel "qris-automation-backend/internal/modules/invoice/model"
	paymentModel "qris-automation-backend/internal/modules/payment/model"
	qrisModel "qris-automation-backend/internal/modules/qris/model"
	webhookModel "qris-automation-backend/internal/modules/webhook/model"
	"qris-automation-backend/internal/platform/crypto"
)

func NewDatabase(cfg *config.Config) (*gorm.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s TimeZone=%s",
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.Name,
		cfg.Database.SSLMode,
		cfg.App.Timezone,
	)

	gormLogLevel := logger.Warn
	if cfg.App.Env == "development" {
		gormLogLevel = logger.Info
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(gormLogLevel),
		NowFunc: func() time.Time {
			return time.Now().UTC()
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to postgres: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get sql.DB: %w", err)
	}

	sqlDB.SetMaxOpenConns(cfg.Database.MaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.Database.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(cfg.DBConnMaxLifetime())

	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping postgres: %w", err)
	}

	log.Println("[Database] Connected successfully to PostgreSQL")
	return db, nil
}

// AutoMigrate runs auto migrations for all tables
func AutoMigrate(db *gorm.DB) error {
	log.Println("[Database] Running auto-migrations...")
	err := db.AutoMigrate(
		&authModel.User{},
		&authModel.Session{},
		&authModel.APIKey{},
		&qrisModel.QRISProfile{},
		&deviceModel.AndroidDevice{},
		&deviceModel.DevicePairingCode{},
		&invoiceModel.Invoice{},
		&invoiceModel.IdempotencyRecord{},
		&paymentModel.PaymentEvent{},
		&paymentModel.PaymentMatch{},
		&webhookModel.WebhookEndpoint{},
		&webhookModel.WebhookDelivery{},
		&auditModel.AuditLog{},
	)
	if err != nil {
		return fmt.Errorf("auto-migration failed: %w", err)
	}
	log.Println("[Database] Auto-migrations completed")
	return nil
}

// SeedInitialData seeds default admin account and sample data if needed
func SeedInitialData(db *gorm.DB, cfg *config.Config) error {
	var count int64
	if err := db.Model(&authModel.User{}).Count(&count).Error; err != nil {
		return err
	}

	if count == 0 {
		log.Printf("[Database] Seeding default admin user: %s\n", cfg.App.AdminEmail)
		passHash, err := crypto.HashPassword(cfg.App.AdminPass)
		if err != nil {
			return fmt.Errorf("failed to hash admin password: %w", err)
		}

		admin := authModel.User{
			ID:           uuid.New(),
			Email:        cfg.App.AdminEmail,
			PasswordHash: passHash,
			Name:         cfg.App.AdminName,
			Role:         "admin",
			CreatedAt:    time.Now().UTC(),
			UpdatedAt:    time.Now().UTC(),
		}

		if err := db.Create(&admin).Error; err != nil {
			return fmt.Errorf("failed to create admin: %w", err)
		}
		log.Println("[Database] Default admin user seeded successfully")
	}

	return nil
}
