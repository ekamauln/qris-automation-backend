package model

import (
	"time"

	"github.com/google/uuid"
	qrisModel "qris-automation-backend/internal/modules/qris/model"
)

type InvoiceStatus string

const (
	InvoiceStatusPending           InvoiceStatus = "PENDING"
	InvoiceStatusPaid              InvoiceStatus = "PAID"
	InvoiceStatusExpired           InvoiceStatus = "EXPIRED"
	InvoiceStatusCancelled         InvoiceStatus = "CANCELLED"
	InvoiceStatusLatePaymentReview InvoiceStatus = "LATE_PAYMENT_REVIEW"
)

type Invoice struct {
	ID             uuid.UUID              `gorm:"type:uuid;primaryKey" json:"id"`
	InvoiceNumber  string                 `gorm:"type:varchar(64);uniqueIndex;not null" json:"invoice_number"`
	ExternalID     string                 `gorm:"type:varchar(128);index" json:"external_id"`
	QRISProfileID  uuid.UUID              `gorm:"type:uuid;index;not null" json:"qris_profile_id"`
	QRISProfile    qrisModel.QRISProfile  `gorm:"foreignKey:QRISProfileID" json:"qris_profile,omitempty"`
	BaseAmount     int64                  `gorm:"type:bigint;not null" json:"base_amount"`
	UniqueCode     int                    `gorm:"type:int;not null" json:"unique_code"`
	TotalAmount    int64                  `gorm:"type:bigint;index;not null" json:"total_amount"`
	Currency       string                 `gorm:"type:varchar(10);default:'IDR'" json:"currency"`
	Description    string                 `gorm:"type:text" json:"description"`
	Status         InvoiceStatus          `gorm:"type:varchar(32);index;not null;default:'PENDING'" json:"status"`
	QRImageUrl     string                 `gorm:"type:text" json:"qr_image_url"`
	ExpiredAt      time.Time              `gorm:"index;not null" json:"expired_at"`
	PaidAt         *time.Time             `json:"paid_at,omitempty"`
	PaidEventID    *uuid.UUID             `gorm:"type:uuid;index" json:"paid_event_id,omitempty"`
	IdempotencyKey string                 `gorm:"type:varchar(128);index" json:"idempotency_key,omitempty"`
	CreatedAt      time.Time              `gorm:"index" json:"created_at"`
	UpdatedAt      time.Time              `json:"updated_at"`
}

type IdempotencyRecord struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	Key            string    `gorm:"type:varchar(128);uniqueIndex;not null" json:"key"`
	Scope          string    `gorm:"type:varchar(64);not null" json:"scope"`
	ResponseBody   string    `gorm:"type:text;not null" json:"response_body"`
	ResponseStatus int       `gorm:"not null" json:"response_status"`
	CreatedAt      time.Time `json:"created_at"`
}
