package providers

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/sahintoplusms/backend/internal/middleware"
	"github.com/sahintoplusms/backend/internal/models"
	"github.com/sahintoplusms/backend/internal/pkg/response"
	"gorm.io/gorm"
)

type Handler struct {
	db       *gorm.DB
	registry *Registry
}

func NewHandler(db *gorm.DB, registry *Registry) *Handler {
	return &Handler{db: db, registry: registry}
}

type CreateProviderRequest struct {
	Name      string `json:"name" binding:"required"`
	Type      string `json:"type" binding:"required"`
	BaseURL   string `json:"base_url"`
	APIKey    string `json:"api_key"`
	APISecret string `json:"api_secret"`
	Username  string `json:"username"`
	Password  string `json:"password"`
	SenderID  string `json:"sender_id"`
	IsActive  bool   `json:"is_active"`
	Priority  int    `json:"priority"`
	RateLimit int    `json:"rate_limit"`
	MaxParts  int    `json:"max_parts"`
}

type UpdateProviderRequest struct {
	Name      string `json:"name"`
	BaseURL   string `json:"base_url"`
	APIKey    string `json:"api_key"`
	APISecret string `json:"api_secret"`
	Username  string `json:"username"`
	Password  string `json:"password"`
	SenderID  string `json:"sender_id"`
	IsActive  *bool  `json:"is_active"`
	Priority  *int   `json:"priority"`
	RateLimit *int   `json:"rate_limit"`
	MaxParts  *int   `json:"max_parts"`
}

func (h *Handler) ListProviders(c *fiber.Ctx) error {
	role := middleware.GetUserRole(c)
	if role != string(models.RoleAdmin) && role != string(models.RoleAnaBayi) {
		return response.Forbidden(c, "admin or anabAYI access required")
	}

	var providers []models.Provider
	if err := h.db.Order("priority DESC").Find(&providers).Error; err != nil {
		return response.InternalError(c, "failed to fetch providers")
	}

	availableTypes := h.registry.List()

	return response.Success(c, fiber.Map{
		"providers":       providers,
		"available_types": availableTypes,
	})
}

func (h *Handler) GetProvider(c *fiber.Ctx) error {
	role := middleware.GetUserRole(c)
	if role != string(models.RoleAdmin) && role != string(models.RoleAnaBayi) {
		return response.Forbidden(c, "admin or anabAYI access required")
	}

	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return response.BadRequest(c, "invalid provider ID")
	}

	var provider models.Provider
	if err := h.db.First(&provider, id).Error; err != nil {
		return response.NotFound(c, "provider not found")
	}

	return response.Success(c, provider)
}

func (h *Handler) CreateProvider(c *fiber.Ctx) error {
	role := middleware.GetUserRole(c)
	if role != string(models.RoleAdmin) && role != string(models.RoleAnaBayi) {
		return response.Forbidden(c, "admin or anabAYI access required")
	}

	var req CreateProviderRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, err.Error())
	}

	if !h.registry.Has(req.Type) {
		return response.BadRequest(c, "unsupported provider type")
	}

	provider := models.Provider{
		Name:      req.Name,
		Type:      models.ProviderType(req.Type),
		BaseURL:   req.BaseURL,
		APIKey:    req.APIKey,
		APISecret: req.APISecret,
		Username:  req.Username,
		Password:  req.Password,
		SenderID:  req.SenderID,
		IsActive:  req.IsActive,
		Priority:  req.Priority,
		RateLimit: req.RateLimit,
		MaxParts:  req.MaxParts,
	}

	if err := h.db.Create(&provider).Error; err != nil {
		return response.InternalError(c, "failed to create provider")
	}

	return response.Created(c, provider)
}

func (h *Handler) UpdateProvider(c *fiber.Ctx) error {
	role := middleware.GetUserRole(c)
	if role != string(models.RoleAdmin) && role != string(models.RoleAnaBayi) {
		return response.Forbidden(c, "admin or anabAYI access required")
	}

	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return response.BadRequest(c, "invalid provider ID")
	}

	var provider models.Provider
	if err := h.db.First(&provider, id).Error; err != nil {
		return response.NotFound(c, "provider not found")
	}

	var req UpdateProviderRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, err.Error())
	}

	updates := make(map[string]interface{})
	if req.Name != "" {
		updates["name"] = req.Name
	}
	if req.BaseURL != "" {
		updates["base_url"] = req.BaseURL
	}
	if req.APIKey != "" {
		updates["api_key"] = req.APIKey
	}
	if req.APISecret != "" {
		updates["api_secret"] = req.APISecret
	}
	if req.Username != "" {
		updates["username"] = req.Username
	}
	if req.Password != "" {
		updates["password"] = req.Password
	}
	if req.SenderID != "" {
		updates["sender_id"] = req.SenderID
	}
	if req.IsActive != nil {
		updates["is_active"] = *req.IsActive
	}
	if req.Priority != nil {
		updates["priority"] = *req.Priority
	}
	if req.RateLimit != nil {
		updates["rate_limit"] = *req.RateLimit
	}
	if req.MaxParts != nil {
		updates["max_parts"] = *req.MaxParts
	}

	if err := h.db.Model(&provider).Updates(updates).Error; err != nil {
		return response.InternalError(c, "failed to update provider")
	}

	return response.Success(c, provider)
}

func (h *Handler) DeleteProvider(c *fiber.Ctx) error {
	role := middleware.GetUserRole(c)
	if role != string(models.RoleAdmin) && role != string(models.RoleAnaBayi) {
		return response.Forbidden(c, "admin or anabAYI access required")
	}

	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return response.BadRequest(c, "invalid provider ID")
	}

	if err := h.db.Delete(&models.Provider{}, id).Error; err != nil {
		return response.InternalError(c, "failed to delete provider")
	}

	return response.SuccessWithMessage(c, "provider deleted successfully", nil)
}
