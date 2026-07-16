package phonebook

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

func (r *Repository) CreateContact(contact *models.Contact) error {
	return r.db.Create(contact).Error
}

func (r *Repository) FindContactByID(id uint) (*models.Contact, error) {
	var contact models.Contact
	err := r.db.Preload("Groups").First(&contact, id).Error
	if err != nil {
		return nil, err
	}
	return &contact, nil
}

func (r *Repository) FindContactByPhone(accountID uint, phone string) (*models.Contact, error) {
	var contact models.Contact
	err := r.db.Where("account_id = ? AND phone = ?", accountID, phone).First(&contact).Error
	if err != nil {
		return nil, err
	}
	return &contact, nil
}

func (r *Repository) UpdateContact(contact *models.Contact) error {
	return r.db.Save(contact).Error
}

func (r *Repository) DeleteContact(id uint) error {
	return r.db.Delete(&models.Contact{}, id).Error
}

func (r *Repository) ListContacts(accountID uint, filter ContactListFilter) ([]models.Contact, int64, error) {
	var contacts []models.Contact
	var total int64

	query := r.db.Model(&models.Contact{}).Where("account_id = ?", accountID)

	if filter.Search != "" {
		query = query.Where("phone ILIKE ? OR first_name ILIKE ? OR last_name ILIKE ? OR company ILIKE ?",
			"%"+filter.Search+"%", "%"+filter.Search+"%", "%"+filter.Search+"%", "%"+filter.Search+"%")
	}

	if filter.GroupID > 0 {
		query = query.Joins("JOIN contact_group_members ON contact_group_members.contact_id = contacts.id").
			Where("contact_group_members.group_id = ?", filter.GroupID)
	}

	if filter.IsActive != nil {
		query = query.Where("is_active = ?", *filter.IsActive)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (filter.Page - 1) * filter.PerPage
	if err := query.Preload("Groups").Order("created_at DESC").Offset(offset).Limit(filter.PerPage).Find(&contacts).Error; err != nil {
		return nil, 0, err
	}

	return contacts, total, nil
}

func (r *Repository) SetContactGroups(contactID uint, groupIDs []uint) error {
	contact := &models.Contact{ID: contactID}
	return r.db.Model(contact).Association("Groups").Replace(groupIDs)
}

func (r *Repository) CountContactsByAccount(accountID uint) int64 {
	var count int64
	r.db.Model(&models.Contact{}).Where("account_id = ?", accountID).Count(&count)
	return count
}

func (r *Repository) CreateGroup(group *models.ContactGroup) error {
	return r.db.Create(group).Error
}

func (r *Repository) FindGroupByID(id uint) (*models.ContactGroup, error) {
	var group models.ContactGroup
	err := r.db.First(&group, id).Error
	if err != nil {
		return nil, err
	}
	return &group, nil
}

func (r *Repository) UpdateGroup(group *models.ContactGroup) error {
	return r.db.Save(group).Error
}

func (r *Repository) DeleteGroup(id uint) error {
	return r.db.Delete(&models.ContactGroup{}, id).Error
}

func (r *Repository) ListGroups(accountID uint, page, perPage int) ([]models.ContactGroup, int64, error) {
	var groups []models.ContactGroup
	var total int64

	query := r.db.Model(&models.ContactGroup{}).Where("account_id = ?", accountID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * perPage
	if err := query.Order("name ASC").Offset(offset).Limit(perPage).Find(&groups).Error; err != nil {
		return nil, 0, err
	}

	return groups, total, nil
}

func (r *Repository) UpdateGroupCount(groupID uint) error {
	var count int64
	r.db.Model(&models.Contact{}).Joins("JOIN contact_group_members ON contact_group_members.contact_id = contacts.id").
		Where("contact_group_members.group_id = ? AND contacts.deleted_at IS NULL", groupID).Count(&count)

	return r.db.Model(&models.ContactGroup{}).Where("id = ?", groupID).Update("count", count).Error
}

func (r *Repository) FindDuplicatePhone(accountID uint, phone string) bool {
	var count int64
	r.db.Model(&models.Contact{}).Where("account_id = ? AND phone = ?", accountID, phone).Count(&count)
	return count > 0
}

func (r *Repository) BulkCreateContacts(contacts []models.Contact) error {
	if len(contacts) == 0 {
		return nil
	}
	return r.db.CreateInBatches(contacts, 100).Error
}

func (r *Repository) GetAllContactsByAccount(accountID uint) ([]models.Contact, error) {
	var contacts []models.Contact
	err := r.db.Where("account_id = ?", accountID).Find(&contacts).Error
	return contacts, err
}
