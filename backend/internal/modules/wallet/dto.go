package wallet

import (
	"time"

	"github.com/sahintoplusms/backend/internal/models"
)

type TransferRequest struct {
	ToAccountID uint                `json:"to_account_id" binding:"required"`
	CreditType  models.CreditType   `json:"credit_type" binding:"required"`
	Amount      float64             `json:"amount" binding:"required,gt=0"`
	Description string              `json:"description"`
}

type TopUpRequest struct {
	AccountID  uint              `json:"account_id" binding:"required"`
	CreditType models.CreditType `json:"credit_type" binding:"required"`
	Amount     float64           `json:"amount" binding:"required,gt=0"`
	Description string           `json:"description"`
}

type WalletResponse struct {
	ID           uint    `json:"id"`
	AccountID    uint    `json:"account_id"`
	SMSCredit    float64 `json:"sms_credit"`
	RedSMSCredit float64 `json:"red_sms_credit"`
}

type TransactionResponse struct {
	ID               uint                           `json:"id"`
	AccountID        uint                           `json:"account_id"`
	TransactionType  models.WalletTransactionType   `json:"transaction_type"`
	CreditType       models.CreditType              `json:"credit_type"`
	Amount           float64                        `json:"amount"`
	BalanceBefore    float64                        `json:"balance_before"`
	BalanceAfter     float64                        `json:"balance_after"`
	RelatedAccountID *uint                          `json:"related_account_id"`
	Description      string                         `json:"description"`
	Status           models.WalletTransactionStatus `json:"status"`
	CreatedAt        time.Time                      `json:"created_at"`
}

type TransactionListResponse struct {
	Items []TransactionResponse `json:"items"`
	Total int64                 `json:"total"`
	Page  int                   `json:"page"`
	Limit int                   `json:"limit"`
}

func ToWalletResponse(wallet *models.Wallet) WalletResponse {
	return WalletResponse{
		ID:           wallet.ID,
		AccountID:    wallet.AccountID,
		SMSCredit:    wallet.SMSCredit,
		RedSMSCredit: wallet.RedSMSCredit,
	}
}

func ToTransactionResponse(tx *models.WalletTransaction) TransactionResponse {
	return TransactionResponse{
		ID:               tx.ID,
		AccountID:        tx.AccountID,
		TransactionType:  tx.TransactionType,
		CreditType:       tx.CreditType,
		Amount:           tx.Amount,
		BalanceBefore:    tx.BalanceBefore,
		BalanceAfter:     tx.BalanceAfter,
		RelatedAccountID: tx.RelatedAccountID,
		Description:      tx.Description,
		Status:           tx.Status,
		CreatedAt:        tx.CreatedAt,
	}
}
