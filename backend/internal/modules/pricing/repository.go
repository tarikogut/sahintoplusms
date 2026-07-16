package pricing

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

func (r *Repository) CreatePlan(plan *models.PricingPlan) error {
	return r.db.Create(plan).Error
}

func (r *Repository) FindPlanByID(id uint) (*models.PricingPlan, error) {
	var plan models.PricingPlan
	err := r.db.First(&plan, id).Error
	if err != nil {
		return nil, err
	}
	return &plan, nil
}

func (r *Repository) UpdatePlan(plan *models.PricingPlan) error {
	return r.db.Save(plan).Error
}

func (r *Repository) DeletePlan(id uint) error {
	return r.db.Delete(&models.PricingPlan{}, id).Error
}

func (r *Repository) ListPlans(page, perPage int) ([]models.PricingPlan, int64, error) {
	var plans []models.PricingPlan
	var total int64

	if err := r.db.Model(&models.PricingPlan{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * perPage
	if err := r.db.Order("created_at DESC").Offset(offset).Limit(perPage).Find(&plans).Error; err != nil {
		return nil, 0, err
	}

	return plans, total, nil
}

func (r *Repository) AssignPlan(ap *models.AccountPricing) error {
	existing := models.AccountPricing{}
	err := r.db.Where("account_id = ? AND pricing_plan_id = ?", ap.AccountID, ap.PricingPlanID).First(&existing).Error
	if err == nil {
		existing.CustomRate = ap.CustomRate
		existing.IsActive = true
		return r.db.Save(&existing).Error
	}
	return r.db.Create(ap).Error
}

func (r *Repository) GetAccountPricing(accountID uint) (*models.AccountPricing, error) {
	var ap models.AccountPricing
	err := r.db.Preload("PricingPlan").Where("account_id = ? AND is_active = ?", accountID, true).First(&ap).Error
	if err != nil {
		return nil, err
	}
	return &ap, nil
}

func (r *Repository) RemoveAccountPricing(accountID, planID uint) error {
	return r.db.Where("account_id = ? AND pricing_plan_id = ?", accountID, planID).Delete(&models.AccountPricing{}).Error
}

func (r *Repository) ListAccountPricings(page, perPage int) ([]models.AccountPricing, int64, error) {
	var pricings []models.AccountPricing
	var total int64

	if err := r.db.Model(&models.AccountPricing{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * perPage
	if err := r.db.Preload("PricingPlan").Order("created_at DESC").Offset(offset).Limit(perPage).Find(&pricings).Error; err != nil {
		return nil, 0, err
	}

	return pricings, total, nil
}
