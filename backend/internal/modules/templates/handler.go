package templates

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

func (h *Handler) CreateTemplate(c *gin.Context) {
	var req CreateTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	accountID := middleware.GetUserID(c)
	result, err := h.service.CreateTemplate(accountID, req)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}

	response.Created(c, result)
}

func (h *Handler) GetTemplate(c *gin.Context) {
	accountID := middleware.GetUserID(c)
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "invalid template ID")
		return
	}

	result, err := h.service.GetTemplate(accountID, uint(id))
	if err != nil {
		response.NotFound(c, "template not found")
		return
	}

	response.Success(c, result)
}

func (h *Handler) UpdateTemplate(c *gin.Context) {
	accountID := middleware.GetUserID(c)
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "invalid template ID")
		return
	}

	var req UpdateTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	result, err := h.service.UpdateTemplate(accountID, uint(id), req)
	if err != nil {
		response.NotFound(c, "template not found")
		return
	}

	response.Success(c, result)
}

func (h *Handler) DeleteTemplate(c *gin.Context) {
	accountID := middleware.GetUserID(c)
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "invalid template ID")
		return
	}

	if err := h.service.DeleteTemplate(accountID, uint(id)); err != nil {
		response.NotFound(c, "template not found")
		return
	}

	response.SuccessWithMessage(c, "template deleted successfully", nil)
}

func (h *Handler) ListTemplates(c *gin.Context) {
	accountID := middleware.GetUserID(c)

	filter := TemplateListFilter{
		Search: c.Query("search"),
	}
	if page, err := strconv.Atoi(c.DefaultQuery("page", "1")); err == nil {
		filter.Page = page
	}
	if perPage, err := strconv.Atoi(c.DefaultQuery("per_page", "20")); err == nil {
		filter.PerPage = perPage
	}

	templates, total, err := h.service.ListTemplates(accountID, filter)
	if err != nil {
		response.InternalError(c, "failed to fetch templates")
		return
	}

	perPage := filter.PerPage
	if perPage < 1 {
		perPage = 20
	}
	response.Paginated(c, templates, total, filter.Page, perPage)
}
