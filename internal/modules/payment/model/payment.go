package model

import (
	"time"

	"github.com/google/uuid"
	deviceModel "qris-automation-backend/internal/modules/device/model"
)

type EventProcessingStatus string

const (
	ProcessingStatusReceived          EventProcessingStatus = "RECEIVED"
	ProcessingStatusMatched           EventProcessingStatus = "MATCHED"
	ProcessingStatusUnmatched         EventProcessingStatus = "UNMATCHED"
	ProcessingStatusAmbiguous         EventProcessingStatus = "AMBIGUOUS"
	ProcessingStatusLatePaymentReview EventProcessingStatus = "LATE_PAYMENT_REVIEW"
	ProcessingStatusRejected          EventProcessingStatus = "REJECTED"
	ProcessingStatusDuplicate         EventProcessingStatus = "DUPLICATE"
)

type PaymentEvent struct {
	ID                   uuid.UUID                 `gorm:"type:uuid;primaryKey" json:"id"`
	DeviceID             uuid.UUID                 `gorm:"type:uuid;index;not null" json:"device_id"`
	Device               deviceModel.AndroidDevice `gorm:"foreignKey:DeviceID" json:"device,omitempty"`
	DeviceEventID        string                    `gorm:"type:varchar(128);index;not null" json:"device_event_id"`
	SourcePackage        string                    `gorm:"type:varchar(128);not null" json:"source_package"`
	EventType            string                    `gorm:"type:varchar(64);default:'PAYMENT_IN'" json:"event_type"`
	Amount               int64                     `gorm:"type:bigint;index;not null" json:"amount"`
	Currency             string                    `gorm:"type:varchar(10);default:'IDR'" json:"currency"`
	TransactionReference *string                   `gorm:"type:varchar(128)" json:"transaction_reference,omitempty"`
	OccurredAt           time.Time                 `gorm:"index;not null" json:"occurred_at"`
	ReceivedAt           time.Time                 `gorm:"index;not null" json:"received_at"`
	ParserID             string                    `gorm:"type:varchar(64)" json:"parser_id"`
	ParserVersion        string                    `gorm:"type:varchar(32)" json:"parser_version"`
	Confidence           float64                   `gorm:"type:decimal(5,2);default:1.0" json:"confidence"`
	ProcessingStatus     EventProcessingStatus     `gorm:"type:varchar(32);index;not null;default:'RECEIVED'" json:"processing_status"`
	PayloadHash          string                    `gorm:"type:varchar(64);index" json:"payload_hash"`
	RedactedMetadata     string                    `gorm:"type:text" json:"redacted_metadata,omitempty"`
	CreatedAt            time.Time                 `json:"created_at"`
	UpdatedAt            time.Time                 `json:"updated_at"`
}

type MatchStatus string

const (
	MatchStatusMatched           MatchStatus = "MATCHED"
	MatchStatusManuallyConfirmed MatchStatus = "MANUALLY_CONFIRMED"
	MatchStatusRejected          MatchStatus = "REJECTED"
)

type PaymentMatch struct {
	ID             uuid.UUID   `gorm:"type:uuid;primaryKey" json:"id"`
	InvoiceID      uuid.UUID   `gorm:"type:uuid;index;not null" json:"invoice_id"`
	PaymentEventID uuid.UUID   `gorm:"type:uuid;uniqueIndex;not null" json:"payment_event_id"`
	PaymentEvent   PaymentEvent `gorm:"foreignKey:PaymentEventID" json:"payment_event,omitempty"`
	MatchStatus    MatchStatus `gorm:"type:varchar(32);not null;default:'MATCHED'" json:"match_status"`
	MatchReason    string      `gorm:"type:text" json:"match_reason"`
	MatchedAt      time.Time   `gorm:"index;not null" json:"matched_at"`
	ReviewedBy     *uuid.UUID  `gorm:"type:uuid" json:"reviewed_by,omitempty"`
	ReviewedAt     *time.Time  `json:"reviewed_at,omitempty"`
	ReviewNotes    *string     `gorm:"type:text" json:"review_notes,omitempty"`
	CreatedAt      time.Time   `json:"created_at"`
	UpdatedAt      time.Time   `json:"updated_at"`
}
