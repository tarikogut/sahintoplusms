package smsroutes

import "time"

type CreateRouteRequest struct {
	Name        string  `json:"name" binding:"required"`
	Prefix      string  `json:"prefix" binding:"required"`
	ProviderID  uint    `json:"provider_id" binding:"required"`
	CostPerPart float64 `json:"cost_per_part" binding:"required"`
	Currency    string  `json:"currency"`
	IsActive    bool    `json:"is_active"`
	Priority    int     `json:"priority"`
	Description string  `json:"description"`
}

type UpdateRouteRequest struct {
	Name        string   `json:"name"`
	Prefix      string   `json:"prefix"`
	ProviderID  *uint    `json:"provider_id"`
	CostPerPart *float64 `json:"cost_per_part"`
	Currency    string   `json:"currency"`
	IsActive    *bool    `json:"is_active"`
	Priority    *int     `json:"priority"`
	Description string   `json:"description"`
}

type RouteResponse struct {
	ID          uint      `json:"id"`
	Name        string    `json:"name"`
	Prefix      string    `json:"prefix"`
	ProviderID  uint      `json:"provider_id"`
	CostPerPart float64   `json:"cost_per_part"`
	Currency    string    `json:"currency"`
	IsActive    bool      `json:"is_active"`
	Priority    int       `json:"priority"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}
