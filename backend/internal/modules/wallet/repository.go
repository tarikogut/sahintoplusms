package wallet

import (
	"github.com/sahintoplusms/backend/internal/models"
	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) GetByAccountID(accountID uint) (*models.Wallet, error) {
	var wallet models.Wallet
	err := r.db.Where("account_id = ?", accountID).First(&wallet).Error
	if err != nil {
		return nil, err
	}
	return &wallet, nil
}

func (r *Repository) Create(wallet *models.Wallet) error {
	return r.db.Create(wallet).Error
}

func (r *Repository) Update(wallet *models.Wallet) error {
	return r.db.Save(wallet).Error
}

func (r *Repository) CreateTransaction(tx *models.WalletTransaction) error {
	return r.db.Create(tx).Error
}

func (r *Repository) ListTransactions(accountID uint, page, limit int, creditType, status string) ([]models.WalletTransaction, int64, error) {
	var transactions []models.WalletTransaction
	var total int64

	query := r.db.Model(&models.WalletTransaction{}).Where("account_id = ?", accountID)

	if creditType != "" {
		query = query.Where("credit_type = ?", creditType)
	}

	if status != "" {
		query = query.Where("status = ?", status)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	if err := query.Offset(offset).Limit(limit).Order("id DESC").Find(&transactions).Error; err != nil {
		return nil, 0, err
	}

	return transactions, total, nil
}

func (r *Repository) GetTransactionByID(id uint) (*models.WalletTransaction, error) {
	var tx models.WalletTransaction
	err := r.db.First(&tx, id).Error
	if err != nil {
		return nil, err
	}
	return &tx, nil
}

func (r *Repository) GetDailyTotals(accountID uint, date string) (sent float64, received float64, err error) {
	type dailyTotal struct {
		Total float64
	}

	var sentResult dailyTotal
	err = r.db.Model(&models.WalletTransaction{}).
		Where("account_id = ? AND DATE(created_at) = ? AND transaction_type IN ?",
			accountID, date, []string{"transfer", "deduction"}).
		Select("COALESCE(SUM(amount), 0) as total").
		Scan(&sentResult).Error
	if err != nil {
		return 0, 0, err
	}

	var receivedResult dailyTotal
	err = r.db.Model(&models.WalletTransaction{}).
		Where("account_id = ? AND DATE(created_at) = ? AND transaction_type = ?",
			accountID, date, "transfer").
		Select("COALESCE(SUM(amount), 0) as total").
		Scan(&receivedResult).Error
	if err != nil {
		return 0, 0, err
	}

	return sentResult.Total, receivedResult.Total, nil
}
