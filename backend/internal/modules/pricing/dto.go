package pricing

import "time"

type CreatePricingPlanRequest struct {
	Name        string  `json:"name" binding:"required"`
	Description string  `json:"description"`
	CostPerPart float64 `json:"cost_per_part" binding:"required"`
	Currency    string  `json:"currency"`
	MinParts    int     `json:"min_parts"`
	MaxParts    int     `json:"max_parts"`
	IsActive    bool    `json:"is_active"`
}

type UpdatePricingPlanRequest struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	CostPerPart *float64 `json:"cost_per_part"`
	Currency    string   `json:"currency"`
	MinParts    *int     `json:"min_parts"`
	MaxParts    *int     `json:"max_parts"`
	IsActive    *bool    `json:"is_active"`
}

type PricingPlanResponse struct {
	ID          uint      `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CostPerPart float64   `json:"cost_per_part"`
	Currency    string    `json:"currency"`
	MinParts    int       `json:"min_parts"`
	MaxParts    int       `json:"max_parts"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
}

type AssignPlanRequest struct {
	AccountID     uint    `json:"account_id" binding:"required"`
	PricingPlanID uint    `json:"pricing_plan_id" binding:"required"`
	CustomRate    *float64 `json:"custom_rate"`
}

type AccountPricingResponse struct {
	ID            uint      `json:"id"`
	AccountID     uint      `json:"account_id"`
	PricingPlanID uint      `json:"pricing_plan_id"`
	PlanName      string    `json:"plan_name"`
	CustomRate    *float64  `json:"custom_rate"`
	CostPerPart   float64   `json:"cost_per_part"`
	IsActive      bool      `json:"is_active"`
	CreatedAt     time.Time `json:"created_at"`
}
