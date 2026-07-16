package pricing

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

func (s *Service) CreatePlan(req CreatePricingPlanRequest) (*PricingPlanResponse, error) {
	plan := models.PricingPlan{
		Name:        req.Name,
		Description: req.Description,
		CostPerPart: req.CostPerPart,
		Currency:    req.Currency,
		MinParts:    req.MinParts,
		MaxParts:    req.MaxParts,
		IsActive:    req.IsActive,
	}

	if plan.Currency == "" {
		plan.Currency = "TRY"
	}
	if plan.MinParts == 0 {
		plan.MinParts = 1
	}
	if plan.MaxParts == 0 {
		plan.MaxParts = 9
	}

	if err := s.repo.CreatePlan(&plan); err != nil {
		return nil, err
	}

	return s.toPlanResponse(&plan), nil
}

func (s *Service) GetPlan(planID uint) (*PricingPlanResponse, error) {
	plan, err := s.repo.FindPlanByID(planID)
	if err != nil {
		return nil, errors.ErrNotFound
	}
	return s.toPlanResponse(plan), nil
}

func (s *Service) UpdatePlan(planID uint, req UpdatePricingPlanRequest) (*PricingPlanResponse, error) {
	plan, err := s.repo.FindPlanByID(planID)
	if err != nil {
		return nil, errors.ErrNotFound
	}

	if req.Name != "" {
		plan.Name = req.Name
	}
	if req.Description != "" {
		plan.Description = req.Description
	}
	if req.CostPerPart != nil {
		plan.CostPerPart = *req.CostPerPart
	}
	if req.Currency != "" {
		plan.Currency = req.Currency
	}
	if req.MinParts != nil {
		plan.MinParts = *req.MinParts
	}
	if req.MaxParts != nil {
		plan.MaxParts = *req.MaxParts
	}
	if req.IsActive != nil {
		plan.IsActive = *req.IsActive
	}

	if err := s.repo.UpdatePlan(plan); err != nil {
		return nil, err
	}

	return s.toPlanResponse(plan), nil
}

func (s *Service) DeletePlan(planID uint) error {
	_, err := s.repo.FindPlanByID(planID)
	if err != nil {
		return errors.ErrNotFound
	}
	return s.repo.DeletePlan(planID)
}

func (s *Service) ListPlans(page, perPage int) ([]PricingPlanResponse, int64, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}

	plans, total, err := s.repo.ListPlans(page, perPage)
	if err != nil {
		return nil, 0, err
	}

	responses := make([]PricingPlanResponse, len(plans))
	for i, p := range plans {
		responses[i] = *s.toPlanResponse(&p)
	}

	return responses, total, nil
}

func (s *Service) AssignPlan(req AssignPlanRequest) (*AccountPricingResponse, error) {
	plan, err := s.repo.FindPlanByID(req.PricingPlanID)
	if err != nil {
		return nil, errors.ErrNotFound
	}

	accountPricing := &models.AccountPricing{
		AccountID:     req.AccountID,
		PricingPlanID: req.PricingPlanID,
		CustomRate:    req.CustomRate,
		IsActive:      true,
	}

	if err := s.repo.AssignPlan(accountPricing); err != nil {
		return nil, err
	}

	costPerPart := plan.CostPerPart
	if req.CustomRate != nil {
		costPerPart = *req.CustomRate
	}

	return &AccountPricingResponse{
		ID:            accountPricing.ID,
		AccountID:     accountPricing.AccountID,
		PricingPlanID: accountPricing.PricingPlanID,
		PlanName:      plan.Name,
		CustomRate:    accountPricing.CustomRate,
		CostPerPart:   costPerPart,
		IsActive:      accountPricing.IsActive,
		CreatedAt:     accountPricing.CreatedAt,
	}, nil
}

func (s *Service) GetAccountPricing(accountID uint) (*AccountPricingResponse, error) {
	ap, err := s.repo.GetAccountPricing(accountID)
	if err != nil {
		return nil, errors.ErrNotFound
	}

	costPerPart := ap.PricingPlan.CostPerPart
	if ap.CustomRate != nil {
		costPerPart = *ap.CustomRate
	}

	return &AccountPricingResponse{
		ID:            ap.ID,
		AccountID:     ap.AccountID,
		PricingPlanID: ap.PricingPlanID,
		PlanName:      ap.PricingPlan.Name,
		CustomRate:    ap.CustomRate,
		CostPerPart:   costPerPart,
		IsActive:      ap.IsActive,
		CreatedAt:     ap.CreatedAt,
	}, nil
}

func (s *Service) RemoveAccountPricing(accountID, planID uint) error {
	return s.repo.RemoveAccountPricing(accountID, planID)
}

func (s *Service) ListAccountPricings(page, perPage int) ([]AccountPricingResponse, int64, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}

	pricings, total, err := s.repo.ListAccountPricings(page, perPage)
	if err != nil {
		return nil, 0, err
	}

	responses := make([]AccountPricingResponse, len(pricings))
	for i, ap := range pricings {
		costPerPart := ap.PricingPlan.CostPerPart
		if ap.CustomRate != nil {
			costPerPart = *ap.CustomRate
		}
		responses[i] = AccountPricingResponse{
			ID:            ap.ID,
			AccountID:     ap.AccountID,
			PricingPlanID: ap.PricingPlanID,
			PlanName:      ap.PricingPlan.Name,
			CustomRate:    ap.CustomRate,
			CostPerPart:   costPerPart,
			IsActive:      ap.IsActive,
			CreatedAt:     ap.CreatedAt,
		}
	}

	return responses, total, nil
}

func (s *Service) toPlanResponse(p *models.PricingPlan) *PricingPlanResponse {
	return &PricingPlanResponse{
		ID:          p.ID,
		Name:        p.Name,
		Description: p.Description,
		CostPerPart: p.CostPerPart,
		Currency:    p.Currency,
		MinParts:    p.MinParts,
		MaxParts:    p.MaxParts,
		IsActive:    p.IsActive,
		CreatedAt:   p.CreatedAt,
	}
}
