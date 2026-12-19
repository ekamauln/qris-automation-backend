package model

import (
	"time"

	"github.com/google/uuid"
)

type QRISProfile struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	Name          string    `gorm:"type:varchar(100);not null" json:"name"`
	MerchantLabel string    `gorm:"type:varchar(100);not null" json:"merchant_label"`
	NMID          string    `gorm:"type:varchar(100)" json:"nmid,omitempty"`
	QRPayload     string    `gorm:"type:text" json:"qr_payload,omitempty"`
	ImagePath     string    `gorm:"type:text;not null" json:"image_path"`
	IsActive      bool      `gorm:"default:true;index" json:"is_active"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}
