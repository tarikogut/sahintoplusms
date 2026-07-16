package models

import (
	"time"

	"gorm.io/gorm"
)

type UserRole string

const (
	RoleAdmin   UserRole = "ADMIN"
	RoleAnaBayi UserRole = "ANABAYI"
	RoleBayi    UserRole = "BAYI"
	RoleMusteri UserRole = "MUSTERI"
)

type User struct {
	ID               uint           `json:"id" gorm:"primaryKey"`
	AccountID        uint           `json:"account_id" gorm:"index;not null"`
	Account          Account        `json:"account" gorm:"foreignKey:AccountID"`
	Username         string         `json:"username" gorm:"uniqueIndex;size:100;not null"`
	Email            string         `json:"email" gorm:"uniqueIndex;size:200;not null"`
	Password         string         `json:"-" gorm:"not null"`
	FirstName        string         `json:"first_name" gorm:"size:100"`
	LastName         string         `json:"last_name" gorm:"size:100"`
	Phone            string         `json:"phone" gorm:"size:20"`
	Role             string         `json:"role" gorm:"size:20;not null;default:'MUSTERI'"`
	ParentID         *uint          `json:"parent_id" gorm:"index"`
	IsActive         bool           `json:"is_active" gorm:"default:true"`
	Status           string         `json:"status" gorm:"size:20;default:'active'"`
	LastLoginAt      *time.Time     `json:"last_login_at"`
	TwoFactorEnabled bool           `json:"two_factor_enabled" gorm:"default:false"`
	TwoFactorSecret  string         `json:"-" gorm:"size:100"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
	DeletedAt        gorm.DeletedAt `json:"-" gorm:"index"`
}
