package settings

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

func (r *Repository) CreateSetting(setting *models.Setting) error {
	return r.db.Create(setting).Error
}

func (r *Repository) FindSettingByID(id uint) (*models.Setting, error) {
	var setting models.Setting
	err := r.db.First(&setting, id).Error
	if err != nil {
		return nil, err
	}
	return &setting, nil
}

func (r *Repository) FindSettingByKey(key string) (*models.Setting, error) {
	var setting models.Setting
	err := r.db.Where("key = ? AND is_active = ?", key, true).First(&setting).Error
	if err != nil {
		return nil, err
	}
	return &setting, nil
}

func (r *Repository) UpdateSetting(setting *models.Setting) error {
	return r.db.Save(setting).Error
}

func (r *Repository) DeleteSetting(id uint) error {
	return r.db.Delete(&models.Setting{}, id).Error
}

func (r *Repository) ListSettings(category string, page, perPage int) ([]models.Setting, int64, error) {
	var settings []models.Setting
	var total int64

	query := r.db.Model(&models.Setting{})

	if category != "" {
		query = query.Where("category = ?", category)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * perPage
	if err := query.Order("category ASC, key ASC").Offset(offset).Limit(perPage).Find(&settings).Error; err != nil {
		return nil, 0, err
	}

	return settings, total, nil
}

func (r *Repository) GetSettingsByCategory(category string) ([]models.Setting, error) {
	var settings []models.Setting
	err := r.db.Where("category = ? AND is_active = ?", category, true).Order("key ASC").Find(&settings).Error
	return settings, err
}

func (r *Repository) GetSettingValue(key string) (string, error) {
	setting, err := r.FindSettingByKey(key)
	if err != nil {
		return "", err
	}
	return setting.Value, nil
}
