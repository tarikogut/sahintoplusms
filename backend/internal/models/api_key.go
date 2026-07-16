package models

import (
	"time"

	"gorm.io/gorm"
)

type APIKey struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	AccountID   uint           `json:"account_id" gorm:"index;not null"`
	Account     Account        `json:"account" gorm:"foreignKey:AccountID"`
	Name        string         `json:"name" gorm:"size:100;not null"`
	Key         string         `json:"key" gorm:"uniqueIndex;size:64;not null"`
	Secret      string         `json:"-" gorm:"size:64;not null"`
	Permissions string         `json:"permissions" gorm:"type:text"`
	IPWhitelist string         `json:"ip_whitelist" gorm:"type:text"`
	IsActive    bool           `json:"is_active" gorm:"default:true"`
	ExpiresAt   *time.Time     `json:"expires_at"`
	LastUsedAt  *time.Time     `json:"last_used_at"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
}
