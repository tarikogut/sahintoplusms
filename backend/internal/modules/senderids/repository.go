package senderids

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

func (r *Repository) CreateSenderID(senderID *models.SenderID) error {
	return r.db.Create(senderID).Error
}

func (r *Repository) FindSenderIDByID(id uint) (*models.SenderID, error) {
	var senderID models.SenderID
	err := r.db.First(&senderID, id).Error
	if err != nil {
		return nil, err
	}
	return &senderID, nil
}

func (r *Repository) UpdateSenderID(senderID *models.SenderID) error {
	return r.db.Save(senderID).Error
}

func (r *Repository) DeleteSenderID(id uint) error {
	return r.db.Delete(&models.SenderID{}, id).Error
}

func (r *Repository) ListSenderIDs(accountID uint, page, perPage int) ([]models.SenderID, int64, error) {
	var senderIDs []models.SenderID
	var total int64

	query := r.db.Model(&models.SenderID{}).Where("account_id = ?", accountID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * perPage
	if err := query.Order("created_at DESC").Offset(offset).Limit(perPage).Find(&senderIDs).Error; err != nil {
		return nil, 0, err
	}

	return senderIDs, total, nil
}

func (r *Repository) ListAllSenderIDs(page, perPage int) ([]models.SenderID, int64, error) {
	var senderIDs []models.SenderID
	var total int64

	if err := r.db.Model(&models.SenderID{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * perPage
	if err := r.db.Order("created_at DESC").Offset(offset).Limit(perPage).Find(&senderIDs).Error; err != nil {
		return nil, 0, err
	}

	return senderIDs, total, nil
}

func (r *Repository) FindByName(accountID uint, name string) (*models.SenderID, error) {
	var senderID models.SenderID
	err := r.db.Where("account_id = ? AND name = ?", accountID, name).First(&senderID).Error
	if err != nil {
		return nil, err
	}
	return &senderID, nil
}

func (r *Repository) CountSenderIDsByAccount(accountID uint) int64 {
	var count int64
	r.db.Model(&models.SenderID{}).Where("account_id = ?", accountID).Count(&count)
	return count
}
