package models

import (
	"time"
)

type SMSRoute struct {
	ID          uint             `gorm:"primaryKey" json:"id"`
	Name        string           `gorm:"size:100;not null" json:"name"`
	Description string           `gorm:"size:500" json:"description"`
	Prefix      string           `gorm:"size:20;not null" json:"prefix"`
	ProviderID  uint             `gorm:"not null" json:"provider_id"`
	Priority    int              `gorm:"default:0" json:"priority"`
	IsActive    bool             `gorm:"default:true" json:"is_active"`
	Provider    Provider `gorm:"foreignKey:ProviderID" json:"provider,omitempty"`
	CreatedAt   time.Time        `json:"created_at"`
	UpdatedAt   time.Time        `json:"updated_at"`
}
