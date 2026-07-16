package settings

import (
	"strconv"

	"github.com/gin-gonic/gin"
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

func (h *Handler) ListSettings(c *gin.Context) {
	role := middleware.GetUserRole(c)
	if role != string(models.RoleAdmin) {
		response.Forbidden(c, "admin access required")
		return
	}

	category := c.Query("category")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	perPage, _ := strconv.Atoi(c.DefaultQuery("per_page", "100"))

	settings, total, err := h.repo.ListSettings(category, page, perPage)
	if err != nil {
		response.InternalError(c, "failed to fetch settings")
		return
	}

	response.Paginated(c, settings, total, page, perPage)
}

func (h *Handler) GetSetting(c *gin.Context) {
	role := middleware.GetUserRole(c)
	if role != string(models.RoleAdmin) {
		response.Forbidden(c, "admin access required")
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "invalid setting ID")
		return
	}

	setting, err := h.repo.FindSettingByID(uint(id))
	if err != nil {
		response.NotFound(c, "setting not found")
		return
	}

	response.Success(c, setting)
}

func (h *Handler) GetSettingByKey(c *gin.Context) {
	role := middleware.GetUserRole(c)
	if role != string(models.RoleAdmin) {
		response.Forbidden(c, "admin access required")
		return
	}

	key := c.Param("key")
	if key == "" {
		response.BadRequest(c, "key is required")
		return
	}

	setting, err := h.repo.FindSettingByKey(key)
	if err != nil {
		response.NotFound(c, "setting not found")
		return
	}

	response.Success(c, setting)
}

func (h *Handler) CreateSetting(c *gin.Context) {
	role := middleware.GetUserRole(c)
	if role != string(models.RoleAdmin) {
		response.Forbidden(c, "admin access required")
		return
	}

	var req CreateSettingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	existing, _ := h.repo.FindSettingByKey(req.Key)
	if existing != nil {
		response.Conflict(c, "setting with this key already exists")
		return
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
		response.InternalError(c, "failed to create setting")
		return
	}

	response.Created(c, setting)
}

func (h *Handler) UpdateSetting(c *gin.Context) {
	role := middleware.GetUserRole(c)
	if role != string(models.RoleAdmin) {
		response.Forbidden(c, "admin access required")
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "invalid setting ID")
		return
	}

	setting, err := h.repo.FindSettingByID(uint(id))
	if err != nil {
		response.NotFound(c, "setting not found")
		return
	}

	var req UpdateSettingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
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
		response.InternalError(c, "failed to update setting")
		return
	}

	response.Success(c, setting)
}

func (h *Handler) DeleteSetting(c *gin.Context) {
	role := middleware.GetUserRole(c)
	if role != string(models.RoleAdmin) {
		response.Forbidden(c, "admin access required")
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "invalid setting ID")
		return
	}

	if err := h.repo.DeleteSetting(uint(id)); err != nil {
		response.InternalError(c, "failed to delete setting")
		return
	}

	response.SuccessWithMessage(c, "setting deleted successfully", nil)
}

func (h *Handler) GetSettingsByCategory(c *gin.Context) {
	category := c.Param("category")
	if category == "" {
		response.BadRequest(c, "category is required")
		return
	}

	settings, err := h.repo.GetSettingsByCategory(category)
	if err != nil {
		response.InternalError(c, "failed to fetch settings")
		return
	}

	result := make(map[string]string)
	for _, s := range settings {
		result[s.Key] = s.Value
	}

	response.Success(c, result)
}
