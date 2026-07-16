package smsroutes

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

func (r *Repository) CreateRoute(route *models.SMSRoute) error {
	return r.db.Create(route).Error
}

func (r *Repository) FindRouteByID(id uint) (*models.SMSRoute, error) {
	var route models.SMSRoute
	err := r.db.Preload("Provider").First(&route, id).Error
	if err != nil {
		return nil, err
	}
	return &route, nil
}

func (r *Repository) UpdateRoute(route *models.SMSRoute) error {
	return r.db.Save(route).Error
}

func (r *Repository) DeleteRoute(id uint) error {
	return r.db.Delete(&models.SMSRoute{}, id).Error
}

func (r *Repository) ListRoutes(page, perPage int) ([]models.SMSRoute, int64, error) {
	var routes []models.SMSRoute
	var total int64

	if err := r.db.Model(&models.SMSRoute{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * perPage
	if err := r.db.Preload("Provider").Order("priority DESC, prefix ASC").Offset(offset).Limit(perPage).Find(&routes).Error; err != nil {
		return nil, 0, err
	}

	return routes, total, nil
}

func (r *Repository) FindByPrefix(prefix string) (*models.SMSRoute, error) {
	var route models.SMSRoute
	err := r.db.Where("prefix = ? AND is_active = ?", prefix, true).First(&route).Error
	if err != nil {
		return nil, err
	}
	return &route, nil
}

func (r *Repository) CountRoutes() int64 {
	var count int64
	r.db.Model(&models.SMSRoute{}).Count(&count)
	return count
}
