package documents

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

func (r *Repository) Create(doc *models.Document) error {
	return r.db.Create(doc).Error
}

func (r *Repository) FindByID(id uint) (*models.Document, error) {
	var doc models.Document
	err := r.db.Preload("Account").Preload("User").First(&doc, id).Error
	return &doc, err
}

func (r *Repository) Update(doc *models.Document) error {
	return r.db.Save(doc).Error
}

func (r *Repository) Delete(id uint) error {
	return r.db.Delete(&models.Document{}, id).Error
}

func (r *Repository) ListByAccount(accountID uint, page, perPage int, status string) ([]models.Document, int64, error) {
	var docs []models.Document
	var total int64

	query := r.db.Model(&models.Document{}).Where("account_id = ?", accountID)
	if status != "" {
		query = query.Where("status = ?", status)
	}

	query.Count(&total)

	err := query.Preload("User").Order("created_at DESC").
		Offset((page - 1) * perPage).Limit(perPage).Find(&docs).Error
	return docs, total, err
}

func (r *Repository) ListAll(page, perPage int, status string) ([]models.Document, int64, error) {
	var docs []models.Document
	var total int64

	query := r.db.Model(&models.Document{})
	if status != "" {
		query = query.Where("status = ?", status)
	}

	query.Count(&total)

	err := query.Preload("Account").Preload("User").Order("created_at DESC").
		Offset((page - 1) * perPage).Limit(perPage).Find(&docs).Error
	return docs, total, err
}

func (r *Repository) GetPendingCount() (int64, error) {
	var count int64
	err := r.db.Model(&models.Document{}).Where("status = ?", models.DocumentStatusPending).Count(&count).Error
	return count, err
}
