package models

import (
	"time"

	"gorm.io/gorm"
)

type SenderIDStatus string

const (
	SenderIDStatusPending  SenderIDStatus = "PENDING"
	SenderIDStatusApproved SenderIDStatus = "APPROVED"
	SenderIDStatusRejected SenderIDStatus = "REJECTED"
	SenderIDStatusDisabled SenderIDStatus = "DISABLED"
)

type SenderID struct {
	ID              uint           `json:"id" gorm:"primaryKey"`
	AccountID       uint           `json:"account_id" gorm:"index;not null"`
	Account         Account        `json:"account" gorm:"foreignKey:AccountID"`
	Name            string         `json:"name" gorm:"size:20;not null;index"`
	Status          SenderIDStatus `json:"status" gorm:"size:20;default:'PENDING';index"`
	Description     string         `json:"description" gorm:"size:500"`
	RejectionReason string         `json:"rejection_reason" gorm:"size:500"`
	ApprovedBy      *uint          `json:"approved_by"`
	ApprovedAt      *time.Time     `json:"approved_at"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `json:"-" gorm:"index"`
}
