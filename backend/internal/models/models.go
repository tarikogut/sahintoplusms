package models

import (
	"gorm.io/gorm"
)

func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&Account{},
		&User{},
		&Wallet{},
		&WalletTransaction{},
		&SMSMessage{},
		&SMSBatch{},
		&Contact{},
		&ContactGroup{},
		&SMSTemplate{},
		&SenderID{},
		&Provider{},
		&SMSRoute{},
		&PricingPlan{},
		&AccountPricing{},
		&APIKey{},
		&AuditLog{},
		&Notification{},
		&Setting{},
		&Document{},
	)
}
