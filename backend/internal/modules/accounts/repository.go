package accounts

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

func (r *Repository) Create(account *models.Account) error {
	return r.db.Create(account).Error
}

func (r *Repository) FindByID(id uint) (*models.Account, error) {
	var account models.Account
	err := r.db.First(&account, id).Error
	if err != nil {
		return nil, err
	}
	return &account, nil
}

func (r *Repository) FindByParentID(parentID uint) ([]models.Account, error) {
	var accounts []models.Account
	err := r.db.Where("parent_id = ?", parentID).Find(&accounts).Error
	return accounts, err
}

func (r *Repository) FindByAccountType(accountType models.AccountType) ([]models.Account, error) {
	var accounts []models.Account
	err := r.db.Where("account_type = ?", accountType).Find(&accounts).Error
	return accounts, err
}

func (r *Repository) List(page, limit int, search string, accountType string) ([]models.Account, int64, error) {
	var accounts []models.Account
	var total int64

	query := r.db.Model(&models.Account{})

	if search != "" {
		like := "%" + search + "%"
		query = query.Where(
			"company_name ILIKE ? OR company_code ILIKE ? OR email ILIKE ? OR tax_number ILIKE ?",
			like, like, like, like,
		)
	}

	if accountType != "" {
		query = query.Where("account_type = ?", accountType)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	if err := query.Offset(offset).Limit(limit).Order("id DESC").Find(&accounts).Error; err != nil {
		return nil, 0, err
	}

	return accounts, total, nil
}

func (r *Repository) Update(account *models.Account) error {
	return r.db.Save(account).Error
}

func (r *Repository) Delete(id uint) error {
	return r.db.Delete(&models.Account{}, id).Error
}

func (r *Repository) GetChildrenRecursive(parentID uint) ([]models.Account, error) {
	var accounts []models.Account
	err := r.db.Where("parent_id = ?", parentID).Find(&accounts).Error
	return accounts, err
}

func (r *Repository) CountChildren(parentID uint) (int64, error) {
	var count int64
	err := r.db.Model(&models.Account{}).Where("parent_id = ?", parentID).Count(&count).Error
	return count, err
}

func (r *Repository) FindByCompanyCode(companyCode string) (*models.Account, error) {
	var account models.Account
	err := r.db.Where("company_code = ?", companyCode).First(&account).Error
	if err != nil {
		return nil, err
	}
	return &account, nil
}

func (r *Repository) GetAllChildren(parentID uint) ([]models.Account, error) {
	var accounts []models.Account
	err := r.db.Where("parent_id = ?", parentID).Find(&accounts).Error
	return accounts, err
}
