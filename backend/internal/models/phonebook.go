package models

import (
	"time"

	"gorm.io/gorm"
)

type Contact struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	AccountID uint           `json:"account_id" gorm:"index;not null"`
	Account   Account        `json:"account" gorm:"foreignKey:AccountID"`
	Phone     string         `json:"phone" gorm:"size:20;not null;index"`
	FirstName string         `json:"first_name" gorm:"size:100"`
	LastName  string         `json:"last_name" gorm:"size:100"`
	Email     string         `json:"email" gorm:"size:200"`
	Company   string         `json:"company" gorm:"size:200"`
	Tags      string         `json:"tags" gorm:"type:text"`
	Groups    []ContactGroup `json:"groups" gorm:"many2many:contact_group_members;"`
	IsActive  bool           `json:"is_active" gorm:"default:true"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

type ContactGroup struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	AccountID   uint           `json:"account_id" gorm:"index;not null"`
	Account     Account        `json:"account" gorm:"foreignKey:AccountID"`
	Name        string         `json:"name" gorm:"size:100;not null"`
	Description string         `json:"description" gorm:"size:500"`
	Count       int            `json:"count" gorm:"default:0"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
}

type ContactGroupMember struct {
	ContactID uint `json:"contact_id" gorm:"primaryKey"`
	GroupID   uint `json:"group_id" gorm:"primaryKey"`
}
