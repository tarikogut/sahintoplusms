package models

import (
	"time"

	"gorm.io/gorm"
)

type Wallet struct {
	ID           uint           `json:"id" gorm:"primaryKey"`
	AccountID    uint           `json:"account_id" gorm:"uniqueIndex;not null"`
	Account      Account        `json:"account" gorm:"foreignKey:AccountID"`
	SMSCredit    float64        `json:"sms_credit" gorm:"type:decimal(15,4);default:0"`
	RedSMSCredit float64        `json:"red_sms_credit" gorm:"type:decimal(15,4);default:0"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `json:"-" gorm:"index"`
}

type WalletTransactionType string

const (
	TransactionTypeTransfer   WalletTransactionType = "transfer"
	TransactionTypeDeduction  WalletTransactionType = "deduction"
	TransactionTypeTopUp      WalletTransactionType = "topup"
	TransactionTypeAdjustment WalletTransactionType = "adjustment"
)

type WalletTransactionStatus string

const (
	TransactionStatusCompleted WalletTransactionStatus = "completed"
	TransactionStatusPending   WalletTransactionStatus = "pending"
	TransactionStatusFailed    WalletTransactionStatus = "failed"
)

type CreditType string

const (
	CreditTypeSMS    CreditType = "sms"
	CreditTypeRedSMS CreditType = "red_sms"
)

type WalletTransaction struct {
	ID              uint                     `json:"id" gorm:"primaryKey"`
	WalletID        uint                     `json:"wallet_id" gorm:"not null;index"`
	Wallet          Wallet                   `json:"wallet" gorm:"foreignKey:WalletID"`
	AccountID       uint                     `json:"account_id" gorm:"not null;index"`
	Account         Account                  `json:"account" gorm:"foreignKey:AccountID"`
	TransactionType WalletTransactionType    `json:"transaction_type" gorm:"type:varchar(30);not null"`
	CreditType      CreditType               `json:"credit_type" gorm:"type:varchar(20);not null"`
	Amount          float64                  `json:"amount" gorm:"type:decimal(15,4);not null"`
	BalanceBefore   float64                  `json:"balance_before" gorm:"type:decimal(15,4)"`
	BalanceAfter    float64                  `json:"balance_after" gorm:"type:decimal(15,4)"`
	RelatedAccountID *uint                   `json:"related_account_id" gorm:"index"`
	RelatedAccount   *Account                `json:"related_account,omitempty" gorm:"foreignKey:RelatedAccountID"`
	Description      string                  `json:"description" gorm:"type:varchar(500)"`
	Status           WalletTransactionStatus `json:"status" gorm:"type:varchar(20);not null;default:'completed'"`
	CreatedAt        time.Time               `json:"created_at"`
	UpdatedAt        time.Time               `json:"updated_at"`
	DeletedAt        gorm.DeletedAt          `json:"-" gorm:"index"`
}
