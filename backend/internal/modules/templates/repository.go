package templates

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

func (r *Repository) CreateTemplate(template *models.SMSTemplate) error {
	return r.db.Create(template).Error
}

func (r *Repository) FindTemplateByID(id uint) (*models.SMSTemplate, error) {
	var template models.SMSTemplate
	err := r.db.First(&template, id).Error
	if err != nil {
		return nil, err
	}
	return &template, nil
}

func (r *Repository) UpdateTemplate(template *models.SMSTemplate) error {
	return r.db.Save(template).Error
}

func (r *Repository) DeleteTemplate(id uint) error {
	return r.db.Delete(&models.SMSTemplate{}, id).Error
}

func (r *Repository) ListTemplates(accountID uint, filter TemplateListFilter) ([]models.SMSTemplate, int64, error) {
	var templates []models.SMSTemplate
	var total int64

	query := r.db.Model(&models.SMSTemplate{}).Where("account_id = ?", accountID)

	if filter.Search != "" {
		query = query.Where("name ILIKE ? OR content ILIKE ?", "%"+filter.Search+"%", "%"+filter.Search+"%")
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (filter.Page - 1) * filter.PerPage
	if err := query.Order("created_at DESC").Offset(offset).Limit(filter.PerPage).Find(&templates).Error; err != nil {
		return nil, 0, err
	}

	return templates, total, nil
}

func (r *Repository) CountTemplatesByAccount(accountID uint) int64 {
	var count int64
	r.db.Model(&models.SMSTemplate{}).Where("account_id = ?", accountID).Count(&count)
	return count
}
