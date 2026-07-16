package models

import (
	"time"

	"gorm.io/gorm"
)

type Setting struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	Key         string         `json:"key" gorm:"uniqueIndex;size:200;not null"`
	Value       string         `json:"value" gorm:"type:text;not null"`
	Category    string         `json:"category" gorm:"size:100;not null;index"`
	Description string         `json:"description" gorm:"size:500"`
	DataType    string         `json:"data_type" gorm:"size:20;default:'string'"`
	IsActive    bool           `json:"is_active" gorm:"default:true"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
}
