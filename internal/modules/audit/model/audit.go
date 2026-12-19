package model

import (
	"time"

	"github.com/google/uuid"
)

type AuditLog struct {
	ID        uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	UserID    *uuid.UUID `gorm:"type:uuid;index" json:"user_id,omitempty"`
	Action    string     `gorm:"type:varchar(64);not null" json:"action"`
	Entity    string     `gorm:"type:varchar(64);not null" json:"entity"`
	EntityID  string     `gorm:"type:varchar(64)" json:"entity_id"`
	Metadata  string     `gorm:"type:text" json:"metadata,omitempty"`
	IPAddress string     `gorm:"type:varchar(50)" json:"ip_address,omitempty"`
	UserAgent string     `gorm:"type:text" json:"user_agent,omitempty"`
	CreatedAt time.Time  `gorm:"index;not null" json:"created_at"`
}
