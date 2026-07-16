package apikeys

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

func (r *Repository) CreateAPIKey(key *models.APIKey) error {
	return r.db.Create(key).Error
}

func (r *Repository) FindAPIKeyByID(id uint) (*models.APIKey, error) {
	var key models.APIKey
	err := r.db.First(&key, id).Error
	if err != nil {
		return nil, err
	}
	return &key, nil
}

func (r *Repository) FindAPIKeyByKey(keyStr string) (*models.APIKey, error) {
	var key models.APIKey
	err := r.db.Where("key = ? AND is_active = ?", keyStr, true).First(&key).Error
	if err != nil {
		return nil, err
	}
	return &key, nil
}

func (r *Repository) UpdateAPIKey(key *models.APIKey) error {
	return r.db.Save(key).Error
}

func (r *Repository) DeleteAPIKey(id uint) error {
	return r.db.Delete(&models.APIKey{}, id).Error
}

func (r *Repository) ListAPIKeys(accountID uint, page, perPage int) ([]models.APIKey, int64, error) {
	var keys []models.APIKey
	var total int64

	query := r.db.Model(&models.APIKey{}).Where("account_id = ?", accountID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * perPage
	if err := query.Order("created_at DESC").Offset(offset).Limit(perPage).Find(&keys).Error; err != nil {
		return nil, 0, err
	}

	return keys, total, nil
}

func (r *Repository) UpdateLastUsed(id uint) error {
	return r.db.Model(&models.APIKey{}).Where("id = ?", id).Update("last_used_at", gorm.Expr("NOW()")).Error
}
