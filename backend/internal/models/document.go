package models

import (
	"time"

	"gorm.io/gorm"
)

type DocumentStatus string

const (
	DocumentStatusPending  DocumentStatus = "PENDING"
	DocumentStatusApproved DocumentStatus = "APPROVED"
	DocumentStatusRejected DocumentStatus = "REJECTED"
)

type DocumentType string

const (
	DocumentTypeContract    DocumentType = "CONTRACT"
	DocumentTypeInvoice     DocumentType = "INVOICE"
	DocumentTypeIDCard      DocumentType = "ID_CARD"
	DocumentTypeTaxDocument DocumentType = "TAX_DOCUMENT"
	DocumentTypeOther       DocumentType = "OTHER"
)

type Document struct {
	ID            uint           `json:"id" gorm:"primaryKey"`
	AccountID     uint           `json:"account_id" gorm:"index;not null"`
	Account       Account        `json:"account" gorm:"foreignKey:AccountID"`
	UserID        uint           `json:"user_id" gorm:"index;not null"`
	User          User           `json:"user" gorm:"foreignKey:UserID"`
	Title         string         `json:"title" gorm:"size:255;not null"`
	Type          DocumentType   `json:"type" gorm:"size:50;not null"`
	Description   string         `json:"description" gorm:"type:text"`
	FileURL       string         `json:"file_url" gorm:"size:500"`
	Status        DocumentStatus `json:"status" gorm:"size:20;default:'PENDING';index"`
	ReviewNote    string         `json:"review_note" gorm:"type:text"`
	ReviewedBy    *uint          `json:"reviewed_by"`
	ReviewedAt    *time.Time     `json:"reviewed_at"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `json:"-" gorm:"index"`
}

func (Document) TableName() string {
	return "documents"
}
