package wallet

import (
	"errors"

	"github.com/sahintoplusms/backend/internal/models"
	apperrors "github.com/sahintoplusms/backend/internal/pkg/errors"
	"gorm.io/gorm"
)

type Service struct {
	repo *Repository
	db   *gorm.DB
}

func NewService(repo *Repository, db *gorm.DB) *Service {
	return &Service{repo: repo, db: db}
}

func (s *Service) TransferCredits(fromAccountID uint, req TransferRequest, callerAccount *models.Account) (*models.WalletTransaction, error) {
	if fromAccountID == req.ToAccountID {
		return nil, apperrors.ErrSameAccount
	}

	if req.Amount <= 0 {
		return nil, apperrors.ErrInvalidAmount
	}

	if req.CreditType != models.CreditTypeSMS && req.CreditType != models.CreditTypeRedSMS {
		return nil, apperrors.ErrInvalidCreditType
	}

	fromAccount, err := s.getAccountByID(fromAccountID)
	if err != nil {
		return nil, apperrors.ErrNotFound
	}

	toAccount, err := s.getAccountByID(req.ToAccountID)
	if err != nil {
		return nil, apperrors.ErrNotFound
	}

	if callerAccount != nil && !s.isParentOf(callerAccount.ID, fromAccountID) && callerAccount.ID != fromAccountID {
		return nil, apperrors.ErrForbidden
	}

	if !s.isParentOf(fromAccount.ID, toAccount.ID) {
		return nil, apperrors.ErrParentOnly
	}

	senderWallet, err := s.repo.GetByAccountID(fromAccountID)
	if err != nil {
		return nil, apperrors.ErrNotFound
	}

	receiverWallet, err := s.repo.GetByAccountID(req.ToAccountID)
	if err != nil {
		return nil, apperrors.ErrNotFound
	}

	var senderBalance float64
	if req.CreditType == models.CreditTypeSMS {
		senderBalance = senderWallet.SMSCredit
	} else {
		senderBalance = senderWallet.RedSMSCredit
	}

	if senderBalance < req.Amount {
		return nil, apperrors.ErrInsufficientCredits
	}

	tx := s.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	if req.CreditType == models.CreditTypeSMS {
		senderWallet.SMSCredit -= req.Amount
		receiverWallet.SMSCredit += req.Amount
	} else {
		senderWallet.RedSMSCredit -= req.Amount
		receiverWallet.RedSMSCredit += req.Amount
	}

	if err := tx.Save(senderWallet).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	if err := tx.Save(receiverWallet).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	walletTransaction := &models.WalletTransaction{
		WalletID:         senderWallet.ID,
		AccountID:        fromAccountID,
		TransactionType:  models.TransactionTypeTransfer,
		CreditType:       req.CreditType,
		Amount:           req.Amount,
		BalanceBefore:    senderBalance,
		BalanceAfter:     senderBalance - req.Amount,
		RelatedAccountID: &req.ToAccountID,
		Description:      req.Description,
		Status:           models.TransactionStatusCompleted,
	}

	if err := tx.Create(walletTransaction).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	return walletTransaction, nil
}

func (s *Service) GetBalance(accountID uint) (*models.Wallet, error) {
	wallet, err := s.repo.GetByAccountID(accountID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			wallet = &models.Wallet{
				AccountID:    accountID,
				SMSCredit:    0,
				RedSMSCredit: 0,
			}
			if err := s.repo.Create(wallet); err != nil {
				return nil, err
			}
			return wallet, nil
		}
		return nil, err
	}
	return wallet, nil
}

func (s *Service) GetTransactions(accountID uint, page, limit int, creditType, status string) ([]models.WalletTransaction, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	return s.repo.ListTransactions(accountID, page, limit, creditType, status)
}

func (s *Service) GetTransactionByID(id uint) (*models.WalletTransaction, error) {
	return s.repo.GetTransactionByID(id)
}

func (s *Service) GetDailyTotals(accountID uint, date string) (float64, float64, error) {
	return s.repo.GetDailyTotals(accountID, date)
}

func (s *Service) DeductCredits(accountID uint, creditType models.CreditType, amount float64) (*models.WalletTransaction, error) {
	if amount <= 0 {
		return nil, apperrors.ErrInvalidAmount
	}

	if creditType != models.CreditTypeSMS && creditType != models.CreditTypeRedSMS {
		return nil, apperrors.ErrInvalidCreditType
	}

	wallet, err := s.repo.GetByAccountID(accountID)
	if err != nil {
		return nil, apperrors.ErrNotFound
	}

	var currentBalance float64
	if creditType == models.CreditTypeSMS {
		currentBalance = wallet.SMSCredit
	} else {
		currentBalance = wallet.RedSMSCredit
	}

	if currentBalance < amount {
		return nil, apperrors.ErrInsufficientCredits
	}

	tx := s.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	if creditType == models.CreditTypeSMS {
		wallet.SMSCredit -= amount
	} else {
		wallet.RedSMSCredit -= amount
	}

	if err := tx.Save(wallet).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	walletTransaction := &models.WalletTransaction{
		WalletID:        wallet.ID,
		AccountID:       accountID,
		TransactionType: models.TransactionTypeDeduction,
		CreditType:      creditType,
		Amount:          amount,
		BalanceBefore:   currentBalance,
		BalanceAfter:    currentBalance - amount,
		Description:     "SMS credit deduction",
		Status:          models.TransactionStatusCompleted,
	}

	if err := tx.Create(walletTransaction).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	return walletTransaction, nil
}

func (s *Service) TopUpCredits(callerAccountID uint, req TopUpRequest) (*models.WalletTransaction, error) {
	if req.Amount <= 0 {
		return nil, apperrors.ErrInvalidAmount
	}

	if req.CreditType != models.CreditTypeSMS && req.CreditType != models.CreditTypeRedSMS {
		return nil, apperrors.ErrInvalidCreditType
	}

	targetAccount, err := s.getAccountByID(req.AccountID)
	if err != nil {
		return nil, apperrors.ErrNotFound
	}

	if callerAccountID != req.AccountID && !s.isCallerParentOrSelf(callerAccountID, targetAccount) {
		return nil, apperrors.ErrForbidden
	}

	wallet, err := s.repo.GetByAccountID(req.AccountID)
	if err != nil {
		return nil, apperrors.ErrNotFound
	}

	var currentBalance float64
	if req.CreditType == models.CreditTypeSMS {
		currentBalance = wallet.SMSCredit
	} else {
		currentBalance = wallet.RedSMSCredit
	}

	tx := s.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	if req.CreditType == models.CreditTypeSMS {
		wallet.SMSCredit += req.Amount
	} else {
		wallet.RedSMSCredit += req.Amount
	}

	if err := tx.Save(wallet).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	walletTransaction := &models.WalletTransaction{
		WalletID:        wallet.ID,
		AccountID:       req.AccountID,
		TransactionType: models.TransactionTypeTopUp,
		CreditType:      req.CreditType,
		Amount:          req.Amount,
		BalanceBefore:   currentBalance,
		BalanceAfter:    currentBalance + req.Amount,
		Description:     req.Description,
		Status:          models.TransactionStatusCompleted,
	}

	if err := tx.Create(walletTransaction).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	return walletTransaction, nil
}

func (s *Service) isCallerParentOrSelf(callerID uint, target *models.Account) bool {
	if callerID == target.ID {
		return true
	}
	account, err := s.getAccountByID(callerID)
	if err != nil {
		return false
	}
	if account.AccountType == models.AccountTypeAnaBayi {
		return true
	}
	if target.ParentID != nil && *target.ParentID == callerID {
		return true
	}
	return false
}

func (s *Service) isParentOf(parentID, childID uint) bool {
	account, err := s.getAccountByID(childID)
	if err != nil {
		return false
	}
	if account.ParentID == nil {
		return false
	}
	return *account.ParentID == parentID
}

func (s *Service) getAccountByID(id uint) (*models.Account, error) {
	var account models.Account
	err := s.db.First(&account, id).Error
	if err != nil {
		return nil, err
	}
	return &account, nil
}
