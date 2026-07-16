package accounts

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

func (s *Service) CreateAccount(req CreateAccountRequest, callerAccount *models.Account) (*models.Account, error) {
	if err := s.validateHierarchy(callerAccount, req.AccountType); err != nil {
		return nil, err
	}

	if req.ParentID != nil {
		parent, err := s.repo.FindByID(*req.ParentID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, apperrors.ErrNotFound
			}
			return nil, err
		}
		if parent.AccountType == models.AccountTypeMusteri {
			return nil, apperrors.ErrInvalidHierarchy
		}
	}

	existing, _ := s.repo.FindByCompanyCode(req.CompanyCode)
	if existing != nil {
		return nil, apperrors.ErrAlreadyExists
	}

	account := &models.Account{
		ParentID:         req.ParentID,
		AccountType:      req.AccountType,
		CompanyName:      req.CompanyName,
		CompanyCode:      req.CompanyCode,
		TaxNumber:        req.TaxNumber,
		TaxOffice:        req.TaxOffice,
		AuthorizedPerson: req.AuthorizedPerson,
		Phone:            req.Phone,
		Mobile:           req.Mobile,
		Email:            req.Email,
		Address:          req.Address,
		City:             req.City,
		District:         req.District,
		Country:          req.Country,
		Status:           "active",
	}

	tx := s.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	if err := tx.Create(account).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	wallet := &models.Wallet{
		AccountID:    account.ID,
		SMSCredit:    0,
		RedSMSCredit: 0,
	}
	if err := tx.Create(wallet).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	return account, nil
}

func (s *Service) validateHierarchy(caller *models.Account, targetType models.AccountType) error {
	if caller == nil {
		return apperrors.ErrUnauthorized
	}

	switch caller.AccountType {
	case models.AccountTypeAnaBayi:
		if targetType == models.AccountTypeBayi || targetType == models.AccountTypeMusteri {
			return nil
		}
	case models.AccountTypeBayi:
		if targetType == models.AccountTypeMusteri {
			return nil
		}
	}

	return apperrors.ErrInvalidHierarchy
}

func (s *Service) GetAccount(id uint, callerAccount *models.Account) (*models.Account, error) {
	account, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.ErrNotFound
		}
		return nil, err
	}

	if callerAccount != nil && callerAccount.ID != account.ID {
		if callerAccount.AccountType == models.AccountTypeMusteri {
			return nil, apperrors.ErrForbidden
		}
		if account.ParentID == nil || *account.ParentID != callerAccount.ID {
			return nil, apperrors.ErrForbidden
		}
	}

	return account, nil
}

func (s *Service) ListAccounts(page, limit int, search, accountType string, callerAccount *models.Account) ([]models.Account, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	return s.repo.List(page, limit, search, accountType)
}

func (s *Service) UpdateAccount(id uint, req UpdateAccountRequest, callerAccount *models.Account) (*models.Account, error) {
	account, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.ErrNotFound
		}
		return nil, err
	}

	if callerAccount != nil && callerAccount.ID != account.ID {
		if callerAccount.AccountType != models.AccountTypeAnaBayi {
			return nil, apperrors.ErrForbidden
		}
	}

	if req.CompanyName != "" {
		account.CompanyName = req.CompanyName
	}
	if req.CompanyCode != "" && req.CompanyCode != account.CompanyCode {
		existing, _ := s.repo.FindByCompanyCode(req.CompanyCode)
		if existing != nil {
			return nil, apperrors.ErrAlreadyExists
		}
		account.CompanyCode = req.CompanyCode
	}
	if req.TaxNumber != "" {
		account.TaxNumber = req.TaxNumber
	}
	if req.TaxOffice != "" {
		account.TaxOffice = req.TaxOffice
	}
	if req.AuthorizedPerson != "" {
		account.AuthorizedPerson = req.AuthorizedPerson
	}
	if req.Phone != "" {
		account.Phone = req.Phone
	}
	if req.Mobile != "" {
		account.Mobile = req.Mobile
	}
	if req.Email != "" {
		account.Email = req.Email
	}
	if req.Address != "" {
		account.Address = req.Address
	}
	if req.City != "" {
		account.City = req.City
	}
	if req.District != "" {
		account.District = req.District
	}
	if req.Country != "" {
		account.Country = req.Country
	}
	if req.ParentID != nil {
		account.ParentID = req.ParentID
	}
	if req.AccountType != "" {
		account.AccountType = req.AccountType
	}

	if err := s.repo.Update(account); err != nil {
		return nil, err
	}

	return account, nil
}

func (s *Service) DeleteAccount(id uint, callerAccount *models.Account) error {
	account, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return apperrors.ErrNotFound
		}
		return err
	}

	if callerAccount != nil && callerAccount.ID != account.ID {
		if callerAccount.AccountType != models.AccountTypeAnaBayi {
			return apperrors.ErrForbidden
		}
	}

	childrenCount, err := s.repo.CountChildren(id)
	if err != nil {
		return err
	}
	if childrenCount > 0 {
		return apperrors.ErrHasChildren
	}

	return s.repo.Delete(id)
}

func (s *Service) GetAccountTree(parentID uint) (*AccountTreeNode, error) {
	account, err := s.repo.FindByID(parentID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.ErrNotFound
		}
		return nil, err
	}

	return s.buildTree(account)
}

func (s *Service) buildTree(account *models.Account) (*AccountTreeNode, error) {
	childrenCount, err := s.repo.CountChildren(account.ID)
	if err != nil {
		return nil, err
	}

	children, err := s.repo.GetAllChildren(account.ID)
	if err != nil {
		return nil, err
	}

	var childNodes []AccountTreeNode
	for _, child := range children {
		node, err := s.buildTree(&child)
		if err != nil {
			return nil, err
		}
		childNodes = append(childNodes, *node)
	}

	node := ToAccountTreeNode(account, childrenCount, childNodes)
	return &node, nil
}

func (s *Service) GetAccountUsers(accountID uint) ([]models.User, error) {
	_, err := s.repo.FindByID(accountID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.ErrNotFound
		}
		return nil, err
	}

	var users []models.User
	if err := s.db.Where("account_id = ?", accountID).Find(&users).Error; err != nil {
		return nil, err
	}
	return users, nil
}

func (s *Service) FindByID(id uint) (*models.Account, error) {
	return s.repo.FindByID(id)
}
