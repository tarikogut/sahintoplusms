package auth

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

func (r *Repository) FindUserByEmail(email string) (*models.User, error) {
	var user models.User
	err := r.db.Preload("Account").Where("email = ? AND status = ?", email, "active").First(&user).Error
	return &user, err
}

func (r *Repository) FindUserByIdentifier(identifier string) (*models.User, error) {
	var user models.User
	err := r.db.Preload("Account").Where("(email = ? OR username = ? OR phone = ?) AND status = ?", identifier, identifier, identifier, "active").First(&user).Error
	return &user, err
}

func (r *Repository) FindUserByID(id uint) (*models.User, error) {
	var user models.User
	err := r.db.Preload("Account").First(&user, id).Error
	return &user, err
}

func (r *Repository) FindUserByEmailIncludingInactive(email string) (*models.User, error) {
	var user models.User
	err := r.db.Preload("Account").Where("email = ?", email).First(&user).Error
	return &user, err
}

func (r *Repository) UpdateUser(user *models.User) error {
	return r.db.Save(user).Error
}

func (r *Repository) CreateAuditLog(log *models.AuditLog) error {
	return r.db.Create(log).Error
}
