package apikeys

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/sahintoplusms/backend/internal/middleware"
	"github.com/sahintoplusms/backend/internal/pkg/response"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) CreateAPIKey(c *gin.Context) {
	var req CreateAPIKeyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	accountID := middleware.GetUserID(c)
	result, err := h.service.CreateAPIKey(accountID, req)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}

	response.Created(c, result)
}

func (h *Handler) GetAPIKey(c *gin.Context) {
	accountID := middleware.GetUserID(c)
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "invalid API key ID")
		return
	}

	result, err := h.service.GetAPIKey(accountID, uint(id))
	if err != nil {
		response.NotFound(c, "API key not found")
		return
	}

	response.Success(c, result)
}

func (h *Handler) ListAPIKeys(c *gin.Context) {
	accountID := middleware.GetUserID(c)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	perPage, _ := strconv.Atoi(c.DefaultQuery("per_page", "20"))

	keys, total, err := h.service.ListAPIKeys(accountID, page, perPage)
	if err != nil {
		response.InternalError(c, "failed to fetch API keys")
		return
	}

	response.Paginated(c, keys, total, page, perPage)
}

func (h *Handler) ToggleAPIKey(c *gin.Context) {
	accountID := middleware.GetUserID(c)
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "invalid API key ID")
		return
	}

	if err := h.service.ToggleAPIKey(accountID, uint(id)); err != nil {
		response.NotFound(c, "API key not found")
		return
	}

	response.SuccessWithMessage(c, "API key status toggled", nil)
}

func (h *Handler) DeleteAPIKey(c *gin.Context) {
	accountID := middleware.GetUserID(c)
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "invalid API key ID")
		return
	}

	if err := h.service.DeleteAPIKey(accountID, uint(id)); err != nil {
		response.NotFound(c, "API key not found")
		return
	}

	response.SuccessWithMessage(c, "API key deleted successfully", nil)
}
