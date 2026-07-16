package models

import (
	"time"

	"gorm.io/gorm"
)

type SMSTemplate struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	AccountID uint           `json:"account_id" gorm:"index;not null"`
	Account   Account        `json:"account" gorm:"foreignKey:AccountID"`
	Name      string         `json:"name" gorm:"size:100;not null"`
	Content   string         `json:"content" gorm:"type:text;not null"`
	Variables string         `json:"variables" gorm:"type:text"`
	IsDefault bool           `json:"is_default" gorm:"default:false"`
	IsActive  bool           `json:"is_active" gorm:"default:true"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}
