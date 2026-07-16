package templates

import (
	"regexp"
	"strings"

	"github.com/sahintoplusms/backend/internal/models"
	"github.com/sahintoplusms/backend/internal/pkg/errors"
	"gorm.io/gorm"
)

type Service struct {
	repo *Repository
	db   *gorm.DB
}

func NewService(repo *Repository, db *gorm.DB) *Service {
	return &Service{repo: repo, db: db}
}

func (s *Service) CreateTemplate(accountID uint, req CreateTemplateRequest) (*TemplateResponse, error) {
	variables := extractVariables(req.Content)

	template := models.SMSTemplate{
		AccountID: accountID,
		Name:      req.Name,
		Content:   req.Content,
		Variables: variables,
		IsActive:  true,
	}

	if err := s.repo.CreateTemplate(&template); err != nil {
		return nil, err
	}

	return s.toResponse(&template), nil
}

func (s *Service) GetTemplate(accountID, templateID uint) (*TemplateResponse, error) {
	template, err := s.repo.FindTemplateByID(templateID)
	if err != nil {
		return nil, errors.ErrNotFound
	}
	if template.AccountID != accountID {
		return nil, errors.ErrNotFound
	}
	return s.toResponse(template), nil
}

func (s *Service) UpdateTemplate(accountID, templateID uint, req UpdateTemplateRequest) (*TemplateResponse, error) {
	template, err := s.repo.FindTemplateByID(templateID)
	if err != nil {
		return nil, errors.ErrNotFound
	}
	if template.AccountID != accountID {
		return nil, errors.ErrNotFound
	}

	if req.Name != "" {
		template.Name = req.Name
	}
	if req.Content != "" {
		template.Content = req.Content
		template.Variables = extractVariables(req.Content)
	}

	if err := s.repo.UpdateTemplate(template); err != nil {
		return nil, err
	}

	return s.toResponse(template), nil
}

func (s *Service) DeleteTemplate(accountID, templateID uint) error {
	template, err := s.repo.FindTemplateByID(templateID)
	if err != nil {
		return errors.ErrNotFound
	}
	if template.AccountID != accountID {
		return errors.ErrNotFound
	}
	return s.repo.DeleteTemplate(templateID)
}

func (s *Service) ListTemplates(accountID uint, filter TemplateListFilter) ([]TemplateResponse, int64, error) {
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.PerPage < 1 || filter.PerPage > 100 {
		filter.PerPage = 20
	}

	templates, total, err := s.repo.ListTemplates(accountID, filter)
	if err != nil {
		return nil, 0, err
	}

	responses := make([]TemplateResponse, len(templates))
	for i, t := range templates {
		responses[i] = *s.toResponse(&t)
	}

	return responses, total, nil
}

func (s *Service) toResponse(t *models.SMSTemplate) *TemplateResponse {
	return &TemplateResponse{
		ID:        t.ID,
		Name:      t.Name,
		Content:   t.Content,
		Variables: t.Variables,
		IsDefault: t.IsDefault,
		IsActive:  t.IsActive,
		CreatedAt: t.CreatedAt,
	}
}

func extractVariables(content string) string {
	re := regexp.MustCompile(`\{(\w+)\}`)
	matches := re.FindAllStringSubmatch(content, -1)
	var vars []string
	for _, match := range matches {
		if len(match) > 1 {
			vars = append(vars, match[1])
		}
	}
	return strings.Join(vars, ",")
}
