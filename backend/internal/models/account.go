package models

import (
	"time"

	"gorm.io/gorm"
)

type AccountType string

const (
	AccountTypeAnaBayi AccountType = "ANABAYI"
	AccountTypeBayi    AccountType = "BAYI"
	AccountTypeMusteri AccountType = "MUSTERI"
)

type Account struct {
	ID              uint           `gorm:"primaryKey" json:"id"`
	ParentID        *uint          `gorm:"index" json:"parent_id"`
	AccountType     AccountType    `gorm:"size:20;not null;index" json:"account_type"`
	CompanyName     string         `gorm:"size:255" json:"company_name"`
	CompanyCode     string         `gorm:"size:50;uniqueIndex" json:"company_code"`
	TaxNumber       string         `gorm:"size:50" json:"tax_number"`
	TaxOffice       string         `gorm:"size:100" json:"tax_office"`
	AuthorizedPerson string        `gorm:"size:200" json:"authorized_person"`
	Phone           string         `gorm:"size:20" json:"phone"`
	Mobile          string         `gorm:"size:20" json:"mobile"`
	Email           string         `gorm:"size:255" json:"email"`
	Address         string         `gorm:"type:text" json:"address"`
	City            string         `gorm:"size:100" json:"city"`
	District        string         `gorm:"size:100" json:"district"`
	Country         string         `gorm:"size:100;default:'Türkiye'" json:"country"`
	Status          string         `gorm:"size:20;default:'active';index" json:"status"`
	Parent          *Account       `gorm:"foreignKey:ParentID" json:"parent,omitempty"`
	Children        []Account      `gorm:"foreignKey:ParentID" json:"children,omitempty"`
	Users           []User         `gorm:"foreignKey:AccountID" json:"users,omitempty"`
	Wallet          *Wallet        `gorm:"foreignKey:AccountID" json:"wallet,omitempty"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Account) TableName() string {
	return "accounts"
}
