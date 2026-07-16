package phonebook

import (
	"encoding/csv"
	"fmt"
	"io"
	"strings"

	"github.com/sahintoplusms/backend/internal/models"
	"github.com/sahintoplusms/backend/internal/pkg/errors"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type Service struct {
	repo   *Repository
	db     *gorm.DB
	logger *zap.Logger
}

func NewService(repo *Repository, db *gorm.DB, logger *zap.Logger) *Service {
	return &Service{
		repo:   repo,
		db:     db,
		logger: logger,
	}
}

func (s *Service) CreateContact(accountID uint, req CreateContactRequest) (*ContactResponse, error) {
	if s.repo.FindDuplicatePhone(accountID, req.Phone) {
		return nil, errors.ErrDuplicatePhone
	}

	contact := models.Contact{
		AccountID: accountID,
		Phone:     req.Phone,
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Email:     req.Email,
		Company:   req.Company,
		Tags:      req.Tags,
		IsActive:  true,
	}

	if err := s.repo.CreateContact(&contact); err != nil {
		return nil, err
	}

	if len(req.GroupIDs) > 0 {
		if err := s.repo.SetContactGroups(contact.ID, req.GroupIDs); err != nil {
			s.logger.Error("failed to set contact groups", zap.Error(err))
		}
		for _, groupID := range req.GroupIDs {
			s.repo.UpdateGroupCount(groupID)
		}
	}

	return s.toContactResponse(&contact), nil
}

func (s *Service) GetContact(accountID, contactID uint) (*ContactResponse, error) {
	contact, err := s.repo.FindContactByID(contactID)
	if err != nil {
		return nil, errors.ErrNotFound
	}
	if contact.AccountID != accountID {
		return nil, errors.ErrNotFound
	}
	return s.toContactResponse(contact), nil
}

func (s *Service) UpdateContact(accountID, contactID uint, req UpdateContactRequest) (*ContactResponse, error) {
	contact, err := s.repo.FindContactByID(contactID)
	if err != nil {
		return nil, errors.ErrNotFound
	}
	if contact.AccountID != accountID {
		return nil, errors.ErrNotFound
	}

	if req.Phone != "" && req.Phone != contact.Phone {
		if s.repo.FindDuplicatePhone(accountID, req.Phone) {
			return nil, errors.ErrDuplicatePhone
		}
		contact.Phone = req.Phone
	}
	if req.FirstName != "" {
		contact.FirstName = req.FirstName
	}
	if req.LastName != "" {
		contact.LastName = req.LastName
	}
	if req.Email != "" {
		contact.Email = req.Email
	}
	if req.Company != "" {
		contact.Company = req.Company
	}
	if req.Tags != "" {
		contact.Tags = req.Tags
	}
	if req.IsActive != nil {
		contact.IsActive = *req.IsActive
	}

	if err := s.repo.UpdateContact(contact); err != nil {
		return nil, err
	}

	if req.GroupIDs != nil {
		if err := s.repo.SetContactGroups(contact.ID, req.GroupIDs); err != nil {
			s.logger.Error("failed to update contact groups", zap.Error(err))
		}
	}

	return s.toContactResponse(contact), nil
}

func (s *Service) DeleteContact(accountID, contactID uint) error {
	contact, err := s.repo.FindContactByID(contactID)
	if err != nil {
		return errors.ErrNotFound
	}
	if contact.AccountID != accountID {
		return errors.ErrNotFound
	}
	return s.repo.DeleteContact(contactID)
}

func (s *Service) ListContacts(accountID uint, filter ContactListFilter) ([]ContactResponse, int64, error) {
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.PerPage < 1 || filter.PerPage > 100 {
		filter.PerPage = 20
	}

	contacts, total, err := s.repo.ListContacts(accountID, filter)
	if err != nil {
		return nil, 0, err
	}

	responses := make([]ContactResponse, len(contacts))
	for i, c := range contacts {
		responses[i] = *s.toContactResponse(&c)
	}

	return responses, total, nil
}

func (s *Service) ImportContacts(accountID uint, file io.Reader, groupIDs []uint) (int, error) {
	reader := csv.NewReader(file)
	reader.LazyQuotes = true
	reader.TrimLeadingSpace = true

	records, err := reader.ReadAll()
	if err != nil {
		return 0, errors.ErrFileFormat
	}

	if len(records) == 0 {
		return 0, errors.ErrBatchEmpty
	}

	headerIdx := 0
	if len(records) > 0 {
		first := strings.ToLower(records[0][0])
		if first == "phone" || first == "telefon" || first == "cep" {
			headerIdx = 1
		}
	}

	imported := 0
	for _, record := range records[headerIdx:] {
		if len(record) == 0 || strings.TrimSpace(record[0]) == "" {
			continue
		}

		phone := strings.TrimSpace(record[0])
		if s.repo.FindDuplicatePhone(accountID, phone) {
			s.logger.Info("duplicate phone skipped", zap.String("phone", phone))
			continue
		}

		contact := models.Contact{
			AccountID: accountID,
			Phone:     phone,
			IsActive:  true,
		}

		if len(record) > 1 {
			contact.FirstName = strings.TrimSpace(record[1])
		}
		if len(record) > 2 {
			contact.LastName = strings.TrimSpace(record[2])
		}
		if len(record) > 3 {
			contact.Email = strings.TrimSpace(record[3])
		}
		if len(record) > 4 {
			contact.Company = strings.TrimSpace(record[4])
		}

		if err := s.repo.CreateContact(&contact); err != nil {
			s.logger.Error("failed to import contact", zap.String("phone", phone), zap.Error(err))
			continue
		}

		if len(groupIDs) > 0 {
			s.repo.SetContactGroups(contact.ID, groupIDs)
		}

		imported++
	}

	for _, groupID := range groupIDs {
		s.repo.UpdateGroupCount(groupID)
	}

	return imported, nil
}

func (s *Service) ExportContacts(accountID uint) ([]models.Contact, error) {
	return s.repo.GetAllContactsByAccount(accountID)
}

func (s *Service) SearchContacts(accountID uint, req SearchRequest) ([]ContactResponse, int64, error) {
	filter := ContactListFilter{
		Search:  req.Query,
		Page:    req.Page,
		PerPage: req.PerPage,
	}
	return s.ListContacts(accountID, filter)
}

func (s *Service) CreateGroup(accountID uint, req CreateGroupRequest) (*GroupResponse, error) {
	group := models.ContactGroup{
		AccountID:   accountID,
		Name:        req.Name,
		Description: req.Description,
	}

	if err := s.repo.CreateGroup(&group); err != nil {
		return nil, err
	}

	return &GroupResponse{
		ID:          group.ID,
		Name:        group.Name,
		Description: group.Description,
		Count:       group.Count,
	}, nil
}

func (s *Service) GetGroup(accountID, groupID uint) (*GroupResponse, error) {
	group, err := s.repo.FindGroupByID(groupID)
	if err != nil {
		return nil, errors.ErrNotFound
	}
	if group.AccountID != accountID {
		return nil, errors.ErrNotFound
	}

	return &GroupResponse{
		ID:          group.ID,
		Name:        group.Name,
		Description: group.Description,
		Count:       group.Count,
	}, nil
}

func (s *Service) UpdateGroup(accountID, groupID uint, req UpdateGroupRequest) (*GroupResponse, error) {
	group, err := s.repo.FindGroupByID(groupID)
	if err != nil {
		return nil, errors.ErrNotFound
	}
	if group.AccountID != accountID {
		return nil, errors.ErrNotFound
	}

	if req.Name != "" {
		group.Name = req.Name
	}
	if req.Description != "" {
		group.Description = req.Description
	}

	if err := s.repo.UpdateGroup(group); err != nil {
		return nil, err
	}

	return &GroupResponse{
		ID:          group.ID,
		Name:        group.Name,
		Description: group.Description,
		Count:       group.Count,
	}, nil
}

func (s *Service) DeleteGroup(accountID, groupID uint) error {
	group, err := s.repo.FindGroupByID(groupID)
	if err != nil {
		return errors.ErrNotFound
	}
	if group.AccountID != accountID {
		return errors.ErrNotFound
	}
	return s.repo.DeleteGroup(groupID)
}

func (s *Service) ListGroups(accountID uint, page, perPage int) ([]GroupResponse, int64, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}

	groups, total, err := s.repo.ListGroups(accountID, page, perPage)
	if err != nil {
		return nil, 0, err
	}

	responses := make([]GroupResponse, len(groups))
	for i, g := range groups {
		responses[i] = GroupResponse{
			ID:          g.ID,
			Name:        g.Name,
			Description: g.Description,
			Count:       g.Count,
		}
	}

	return responses, total, nil
}

func (s *Service) toContactResponse(c *models.Contact) *ContactResponse {
	groups := make([]GroupResponse, len(c.Groups))
	for i, g := range c.Groups {
		groups[i] = GroupResponse{
			ID:          g.ID,
			Name:        g.Name,
			Description: g.Description,
			Count:       g.Count,
		}
	}

	return &ContactResponse{
		ID:        c.ID,
		Phone:     c.Phone,
		FirstName: c.FirstName,
		LastName:  c.LastName,
		Email:     c.Email,
		Company:   c.Company,
		Tags:      c.Tags,
		IsActive:  c.IsActive,
		Groups:    groups,
		CreatedAt: c.CreatedAt,
	}
}

func (s *Service) CountContacts(accountID uint) int64 {
	return s.repo.CountContactsByAccount(accountID)
}

func (s *Service) ExportToCSV(accountID uint) (string, error) {
	contacts, err := s.repo.GetAllContactsByAccount(accountID)
	if err != nil {
		return "", fmt.Errorf("failed to export contacts: %w", err)
	}

	var sb strings.Builder
	sb.WriteString("phone,first_name,last_name,email,company,tags\n")
	for _, c := range contacts {
		sb.WriteString(fmt.Sprintf("%s,%s,%s,%s,%s,%s\n", c.Phone, c.FirstName, c.LastName, c.Email, c.Company, c.Tags))
	}

	return sb.String(), nil
}
