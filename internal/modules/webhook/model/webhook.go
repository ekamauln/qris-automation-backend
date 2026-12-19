package model

import (
	"time"

	"github.com/google/uuid"
)

type WebhookDeliveryStatus string

const (
	DeliveryStatusPending WebhookDeliveryStatus = "PENDING"
	DeliveryStatusRetry   WebhookDeliveryStatus = "RETRY"
	DeliveryStatusSuccess WebhookDeliveryStatus = "SUCCESS"
	DeliveryStatusFailed  WebhookDeliveryStatus = "FAILED"
	DeliveryStatusDead    WebhookDeliveryStatus = "DEAD"
)

type WebhookEndpoint struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	URL       string    `gorm:"type:text;not null" json:"url"`
	Secret    string    `gorm:"type:varchar(128);not null" json:"-"`
	Events    string    `gorm:"type:varchar(255);default:'payment.success'" json:"events"` // Comma-separated or 'all'
	IsActive  bool      `gorm:"default:true;index" json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type WebhookDelivery struct {
	ID             uuid.UUID             `gorm:"type:uuid;primaryKey" json:"id"`
	EventID        string                `gorm:"type:varchar(64);index;not null" json:"event_id"`
	EventType      string                `gorm:"type:varchar(64);index;not null" json:"event_type"`
	EndpointID     uuid.UUID             `gorm:"type:uuid;index;not null" json:"endpoint_id"`
	Endpoint       WebhookEndpoint       `gorm:"foreignKey:EndpointID" json:"endpoint,omitempty"`
	InvoiceID      uuid.UUID             `gorm:"type:uuid;index;not null" json:"invoice_id"`
	Payload        string                `gorm:"type:text;not null" json:"payload"`
	Status         WebhookDeliveryStatus `gorm:"type:varchar(32);index;not null;default:'PENDING'" json:"status"`
	AttemptCount   int                   `gorm:"default:0" json:"attempt_count"`
	NextAttemptAt  time.Time             `gorm:"index;not null" json:"next_attempt_at"`
	LastHTTPStatus *int                  `json:"last_http_status,omitempty"`
	LastError      *string               `gorm:"type:text" json:"last_error,omitempty"`
	DeliveredAt    *time.Time            `json:"delivered_at,omitempty"`
	CreatedAt      time.Time             `gorm:"index" json:"created_at"`
	UpdatedAt      time.Time             `json:"updated_at"`
}
