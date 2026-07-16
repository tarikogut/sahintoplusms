package models

import (
	"time"
)

type AuditLog struct {
	ID         uint      `json:"id" gorm:"primaryKey"`
	UserID     uint      `json:"user_id" gorm:"index"`
	User       *User     `json:"user" gorm:"foreignKey:UserID"`
	AccountID  uint      `json:"account_id" gorm:"index"`
	Account    *Account  `json:"account" gorm:"foreignKey:AccountID"`
	Action     string    `json:"action" gorm:"size:100;not null;index"`
	Resource   string    `json:"resource" gorm:"size:100;not null;index"`
	ResourceID string    `json:"resource_id" gorm:"size:50;index"`
	Details    string    `json:"details" gorm:"type:text"`
	IPAddress  string    `json:"ip_address" gorm:"size:45"`
	UserAgent  string    `json:"user_agent" gorm:"size:500"`
	Status     string    `json:"status" gorm:"size:20;default:'success'"`
	CreatedAt  time.Time `json:"created_at"`
}
