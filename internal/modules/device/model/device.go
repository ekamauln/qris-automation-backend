package model

import (
	"time"

	"github.com/google/uuid"
)

type DeviceStatus string

const (
	DeviceStatusActive  DeviceStatus = "ACTIVE"
	DeviceStatusRevoked DeviceStatus = "REVOKED"
	DeviceStatusOffline DeviceStatus = "OFFLINE"
)

type AndroidDevice struct {
	ID                        uuid.UUID    `gorm:"type:uuid;primaryKey" json:"id"`
	Name                      string       `gorm:"type:varchar(100);not null" json:"name"`
	DeviceTokenHash           string       `gorm:"type:varchar(64);uniqueIndex;not null" json:"-"`
	Platform                  string       `gorm:"type:varchar(50);default:'android'" json:"platform"`
	AppVersion                string       `gorm:"type:varchar(50)" json:"app_version"`
	LastSeenAt                time.Time    `gorm:"index" json:"last_seen_at"`
	NotificationAccessEnabled bool         `gorm:"default:false" json:"notification_access_enabled"`
	Status                    DeviceStatus `gorm:"type:varchar(32);default:'ACTIVE';index" json:"status"`
	RevokedAt                 *time.Time   `json:"revoked_at,omitempty"`
	CreatedAt                 time.Time    `json:"created_at"`
	UpdatedAt                 time.Time    `json:"updated_at"`
}

type DevicePairingCode struct {
	ID         uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	Code       string     `gorm:"type:varchar(32);uniqueIndex;not null" json:"code"`
	DeviceName string     `gorm:"type:varchar(100);not null" json:"device_name"`
	ExpiresAt  time.Time  `gorm:"index;not null" json:"expires_at"`
	UsedAt     *time.Time `json:"used_at,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
}
