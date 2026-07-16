package models

import (
	"time"

	"gorm.io/gorm"
)

type SMSStatus string

const (
	SMSStatusPending   SMSStatus = "PENDING"
	SMSStatusQueued    SMSStatus = "QUEUED"
	SMSStatusSent      SMSStatus = "SENT"
	SMSStatusDelivered SMSStatus = "DELIVERED"
	SMSStatusFailed    SMSStatus = "FAILED"
	SMSStatusExpired   SMSStatus = "EXPIRED"
	SMSStatusCancelled SMSStatus = "CANCELLED"
	SMSStatusRejected  SMSStatus = "REJECTED"
	SMSStatusScheduled SMSStatus = "SCHEDULED"
)

type SMSMessage struct {
	ID            uint           `json:"id" gorm:"primaryKey"`
	AccountID     uint           `json:"account_id" gorm:"index;not null"`
	Account       Account        `json:"account" gorm:"foreignKey:AccountID"`
	Recipient     string         `json:"recipient" gorm:"size:20;not null;index"`
	SenderID      string         `json:"sender_id" gorm:"size:20;not null"`
	Message       string         `json:"message" gorm:"type:text;not null"`
	PartCount     int            `json:"part_count" gorm:"default:1"`
	IsFlash       bool           `json:"is_flash" gorm:"default:false"`
	IsUnicode     bool           `json:"is_unicode" gorm:"default:false"`
	Status        SMSStatus      `json:"status" gorm:"size:20;default:'PENDING';index"`
	ProviderID    *uint          `json:"provider_id" gorm:"index"`
	Provider      *Provider      `json:"provider" gorm:"foreignKey:ProviderID"`
	ProviderMsgID string         `json:"provider_msg_id" gorm:"size:100;index"`
	Cost          float64        `json:"cost" gorm:"default:0"`
	ScheduledAt   *time.Time     `json:"scheduled_at" gorm:"index"`
	SentAt        *time.Time     `json:"sent_at"`
	DeliveredAt   *time.Time     `json:"delivered_at"`
	FailedAt      *time.Time     `json:"failed_at"`
	ErrorMessage  string         `json:"error_message" gorm:"type:text"`
	RetryCount    int            `json:"retry_count" gorm:"default:0"`
	MaxRetries    int            `json:"max_retries" gorm:"default:3"`
	BatchID       *uint          `json:"batch_id" gorm:"index"`
	Batch         *SMSBatch      `json:"batch" gorm:"foreignKey:BatchID"`
	TemplateID    *uint          `json:"template_id" gorm:"index"`
	Template      *SMSTemplate   `json:"template" gorm:"foreignKey:TemplateID"`
	RouteID       *uint          `json:"route_id" gorm:"index"`
	Route         *SMSRoute      `json:"route" gorm:"foreignKey:RouteID"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `json:"-" gorm:"index"`
}

type SMSBatch struct {
	ID             uint           `json:"id" gorm:"primaryKey"`
	AccountID      uint           `json:"account_id" gorm:"index;not null"`
	Account        Account        `json:"account" gorm:"foreignKey:AccountID"`
	BatchName      string         `json:"batch_name" gorm:"size:200"`
	TotalCount     int            `json:"total_count" gorm:"default:0"`
	SentCount      int            `json:"sent_count" gorm:"default:0"`
	DeliveredCount int            `json:"delivered_count" gorm:"default:0"`
	FailedCount    int            `json:"failed_count" gorm:"default:0"`
	PendingCount   int            `json:"pending_count" gorm:"default:0"`
	TotalCost      float64        `json:"total_cost" gorm:"default:0"`
	Status         string         `json:"status" gorm:"size:20;default:'PENDING';index"`
	ScheduledAt    *time.Time     `json:"scheduled_at"`
	CompletedAt    *time.Time     `json:"completed_at"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `json:"-" gorm:"index"`
}
