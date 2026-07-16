package models

import (
	"time"

	"gorm.io/gorm"
)

type ProviderType string

const (
	ProviderTypeMock    ProviderType = "mock"
	ProviderTypeNetgsm  ProviderType = "netgsm"
	ProviderTypeIletimerkezi ProviderType = "iletimerkezi"
	ProviderTypeTwilio  ProviderType = "twilio"
)

type Provider struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	Name        string         `json:"name" gorm:"size:100;not null"`
	Type        ProviderType   `json:"type" gorm:"size:50;not null"`
	BaseURL     string         `json:"base_url" gorm:"size:500"`
	APIKey      string         `json:"api_key" gorm:"size:500"`
	APISecret   string         `json:"api_secret" gorm:"size:500"`
	Username    string         `json:"username" gorm:"size:200"`
	Password    string         `json:"password" gorm:"size:500"`
	SenderID    string         `json:"sender_id" gorm:"size:20"`
	IsActive    bool           `json:"is_active" gorm:"default:true"`
	Priority    int            `json:"priority" gorm:"default:0"`
	RateLimit   int            `json:"rate_limit" gorm:"default:100"`
	MaxParts    int            `json:"max_parts" gorm:"default:9"`
	Config      string         `json:"config" gorm:"type:jsonb"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
}
