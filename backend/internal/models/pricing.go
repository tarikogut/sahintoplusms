package models

import (
	"time"

	"gorm.io/gorm"
)

type PricingPlan struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	Name        string         `json:"name" gorm:"size:100;not null"`
	Description string         `json:"description" gorm:"size:500"`
	CostPerPart float64        `json:"cost_per_part" gorm:"not null"`
	Currency    string         `json:"currency" gorm:"size:3;default:'TRY'"`
	MinParts    int            `json:"min_parts" gorm:"default:1"`
	MaxParts    int            `json:"max_parts" gorm:"default:9"`
	IsActive    bool           `json:"is_active" gorm:"default:true"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
}

type AccountPricing struct {
	ID            uint           `json:"id" gorm:"primaryKey"`
	AccountID     uint           `json:"account_id" gorm:"index;not null"`
	Account       Account        `json:"account" gorm:"foreignKey:AccountID"`
	PricingPlanID uint           `json:"pricing_plan_id" gorm:"not null"`
	PricingPlan   PricingPlan    `json:"pricing_plan" gorm:"foreignKey:PricingPlanID"`
	CustomRate    *float64       `json:"custom_rate"`
	IsActive      bool           `json:"is_active" gorm:"default:true"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `json:"-" gorm:"index"`
}
