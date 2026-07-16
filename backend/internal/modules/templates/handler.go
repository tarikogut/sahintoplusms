package templates

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/sahintoplusms/backend/internal/middleware"
	"github.com/sahintoplusms/backend/internal/pkg/response"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) CreateTemplate(c *fiber.Ctx) error {
	var req CreateTemplateRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, err.Error())
	}

	accountID := middleware.GetUserID(c)
	result, err := h.service.CreateTemplate(accountID, req)
	if err != nil {
		return response.InternalError(c, err.Error())
	}

	return response.Created(c, result)
}

func (h *Handler) GetTemplate(c *fiber.Ctx) error {
	accountID := middleware.GetUserID(c)
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return response.BadRequest(c, "invalid template ID")
	}

	result, err := h.service.GetTemplate(accountID, uint(id))
	if err != nil {
		return response.NotFound(c, "template not found")
	}

	return response.Success(c, result)
}

func (h *Handler) UpdateTemplate(c *fiber.Ctx) error {
	accountID := middleware.GetUserID(c)
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return response.BadRequest(c, "invalid template ID")
	}

	var req UpdateTemplateRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, err.Error())
	}

	result, err := h.service.UpdateTemplate(accountID, uint(id), req)
	if err != nil {
		return response.NotFound(c, "template not found")
	}

	return response.Success(c, result)
}

func (h *Handler) DeleteTemplate(c *fiber.Ctx) error {
	accountID := middleware.GetUserID(c)
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return response.BadRequest(c, "invalid template ID")
	}

	if err := h.service.DeleteTemplate(accountID, uint(id)); err != nil {
		return response.NotFound(c, "template not found")
	}

	return response.SuccessWithMessage(c, "template deleted successfully", nil)
}

func (h *Handler) ListTemplates(c *fiber.Ctx) error {
	accountID := middleware.GetUserID(c)

	filter := TemplateListFilter{
		Search: c.Query("search"),
	}
	if page, err := strconv.Atoi(c.Query("page", "1")); err == nil {
		filter.Page = page
	}
	if perPage, err := strconv.Atoi(c.Query("per_page", "20")); err == nil {
		filter.PerPage = perPage
	}

	templates, total, err := h.service.ListTemplates(accountID, filter)
	if err != nil {
		return response.InternalError(c, "failed to fetch templates")
	}

	perPage := filter.PerPage
	if perPage < 1 {
		perPage = 20
	}
	return response.Paginated(c, templates, total, filter.Page, perPage)
}
