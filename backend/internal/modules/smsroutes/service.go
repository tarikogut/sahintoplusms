package smsroutes

import (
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

func (s *Service) CreateRoute(req CreateRouteRequest) (*RouteResponse, error) {
	provider := models.Provider{}
	if err := s.db.First(&provider, req.ProviderID).Error; err != nil {
		return nil, errors.ErrProviderNotFound
	}

	route := models.SMSRoute{
		Name:        req.Name,
		Prefix:      req.Prefix,
		ProviderID:  req.ProviderID,
		IsActive:    req.IsActive,
		Priority:    req.Priority,
		Description: req.Description,
	}

	if err := s.repo.CreateRoute(&route); err != nil {
		return nil, err
	}

	route.Provider = provider
	return s.toResponse(&route), nil
}

func (s *Service) GetRoute(routeID uint) (*RouteResponse, error) {
	route, err := s.repo.FindRouteByID(routeID)
	if err != nil {
		return nil, errors.ErrNotFound
	}
	return s.toResponse(route), nil
}

func (s *Service) UpdateRoute(routeID uint, req UpdateRouteRequest) (*RouteResponse, error) {
	route, err := s.repo.FindRouteByID(routeID)
	if err != nil {
		return nil, errors.ErrNotFound
	}

	if req.Name != "" {
		route.Name = req.Name
	}
	if req.Prefix != "" {
		route.Prefix = req.Prefix
	}
	if req.ProviderID != nil {
		provider := models.Provider{}
		if err := s.db.First(&provider, *req.ProviderID).Error; err != nil {
			return nil, errors.ErrProviderNotFound
		}
		route.ProviderID = *req.ProviderID
	}
	if req.IsActive != nil {
		route.IsActive = *req.IsActive
	}
	if req.Priority != nil {
		route.Priority = *req.Priority
	}
	if req.Description != "" {
		route.Description = req.Description
	}

	if err := s.repo.UpdateRoute(route); err != nil {
		return nil, err
	}

	return s.toResponse(route), nil
}

func (s *Service) DeleteRoute(routeID uint) error {
	_, err := s.repo.FindRouteByID(routeID)
	if err != nil {
		return errors.ErrNotFound
	}
	return s.repo.DeleteRoute(routeID)
}

func (s *Service) ListRoutes(page, perPage int) ([]RouteResponse, int64, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}

	routes, total, err := s.repo.ListRoutes(page, perPage)
	if err != nil {
		return nil, 0, err
	}

	responses := make([]RouteResponse, len(routes))
	for i, r := range routes {
		responses[i] = *s.toResponse(&r)
	}

	return responses, total, nil
}

func (s *Service) toResponse(r *models.SMSRoute) *RouteResponse {
	return &RouteResponse{
		ID:          r.ID,
		Name:        r.Name,
		Prefix:      r.Prefix,
		ProviderID:  r.ProviderID,
		IsActive:    r.IsActive,
		Priority:    r.Priority,
		Description: r.Description,
		CreatedAt:   r.CreatedAt,
	}
}
