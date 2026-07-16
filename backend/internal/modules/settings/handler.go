package settings

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/sahintoplusms/backend/internal/middleware"
	"github.com/sahintoplusms/backend/internal/models"
	"github.com/sahintoplusms/backend/internal/pkg/response"
	"gorm.io/gorm"
)

type Handler struct {
	repo *Repository
	db   *gorm.DB
}

func NewHandler(repo *Repository, db *gorm.DB) *Handler {
	return &Handler{repo: repo, db: db}
}

type CreateSettingRequest struct {
	Key         string `json:"key" binding:"required"`
	Value       string `json:"value" binding:"required"`
	Category    string `json:"category" binding:"required"`
	Description string `json:"description"`
	DataType    string `json:"data_type"`
}

type UpdateSettingRequest struct {
	Value       string `json:"value"`
	Description string `json:"description"`
	DataType    string `json:"data_type"`
	IsActive    *bool  `json:"is_active"`
}

func (h *Handler) ListSettings(c *fiber.Ctx) error {
	role := middleware.GetUserRole(c)
	if role != string(models.RoleAdmin) {
		return response.Forbidden(c, "admin access required")
	}

	category := c.Query("category")
	page, _ := strconv.Atoi(c.Query("page", "1"))
	perPage, _ := strconv.Atoi(c.Query("per_page", "100"))

	settings, total, err := h.repo.ListSettings(category, page, perPage)
	if err != nil {
		return response.InternalError(c, "failed to fetch settings")
	}

	return response.Paginated(c, settings, total, page, perPage)
}

func (h *Handler) GetSetting(c *fiber.Ctx) error {
	role := middleware.GetUserRole(c)
	if role != string(models.RoleAdmin) {
		return response.Forbidden(c, "admin access required")
	}

	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return response.BadRequest(c, "invalid setting ID")
	}

	setting, err := h.repo.FindSettingByID(uint(id))
	if err != nil {
		return response.NotFound(c, "setting not found")
	}

	return response.Success(c, setting)
}

func (h *Handler) GetSettingByKey(c *fiber.Ctx) error {
	role := middleware.GetUserRole(c)
	if role != string(models.RoleAdmin) {
		return response.Forbidden(c, "admin access required")
	}

	key := c.Params("key")
	if key == "" {
		return response.BadRequest(c, "key is required")
	}

	setting, err := h.repo.FindSettingByKey(key)
	if err != nil {
		return response.NotFound(c, "setting not found")
	}

	return response.Success(c, setting)
}

func (h *Handler) CreateSetting(c *fiber.Ctx) error {
	role := middleware.GetUserRole(c)
	if role != string(models.RoleAdmin) {
		return response.Forbidden(c, "admin access required")
	}

	var req CreateSettingRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, err.Error())
	}

	existing, _ := h.repo.FindSettingByKey(req.Key)
	if existing != nil {
		return response.Conflict(c, "setting with this key already exists")
	}

	setting := models.Setting{
		Key:         req.Key,
		Value:       req.Value,
		Category:    req.Category,
		Description: req.Description,
		DataType:    req.DataType,
		IsActive:    true,
	}

	if setting.DataType == "" {
		setting.DataType = "string"
	}

	if err := h.repo.CreateSetting(&setting); err != nil {
		return response.InternalError(c, "failed to create setting")
	}

	return response.Created(c, setting)
}

func (h *Handler) UpdateSetting(c *fiber.Ctx) error {
	role := middleware.GetUserRole(c)
	if role != string(models.RoleAdmin) {
		return response.Forbidden(c, "admin access required")
	}

	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return response.BadRequest(c, "invalid setting ID")
	}

	setting, err := h.repo.FindSettingByID(uint(id))
	if err != nil {
		return response.NotFound(c, "setting not found")
	}

	var req UpdateSettingRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, err.Error())
	}

	if req.Value != "" {
		setting.Value = req.Value
	}
	if req.Description != "" {
		setting.Description = req.Description
	}
	if req.DataType != "" {
		setting.DataType = req.DataType
	}
	if req.IsActive != nil {
		setting.IsActive = *req.IsActive
	}

	if err := h.repo.UpdateSetting(setting); err != nil {
		return response.InternalError(c, "failed to update setting")
	}

	return response.Success(c, setting)
}

func (h *Handler) DeleteSetting(c *fiber.Ctx) error {
	role := middleware.GetUserRole(c)
	if role != string(models.RoleAdmin) {
		return response.Forbidden(c, "admin access required")
	}

	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return response.BadRequest(c, "invalid setting ID")
	}

	if err := h.repo.DeleteSetting(uint(id)); err != nil {
		return response.InternalError(c, "failed to delete setting")
	}

	return response.SuccessWithMessage(c, "setting deleted successfully", nil)
}

func (h *Handler) GetSettingsByCategory(c *fiber.Ctx) error {
	category := c.Params("category")
	if category == "" {
		return response.BadRequest(c, "category is required")
	}

	settings, err := h.repo.GetSettingsByCategory(category)
	if err != nil {
		return response.InternalError(c, "failed to fetch settings")
	}

	result := make(map[string]string)
	for _, s := range settings {
		result[s.Key] = s.Value
	}

	return response.Success(c, result)
}
