package apikeys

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

func (h *Handler) CreateAPIKey(c *fiber.Ctx) error {
	var req CreateAPIKeyRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, err.Error())
	}

	accountID := middleware.GetUserID(c)
	result, err := h.service.CreateAPIKey(accountID, req)
	if err != nil {
		return response.InternalError(c, err.Error())
	}

	return response.Created(c, result)
}

func (h *Handler) GetAPIKey(c *fiber.Ctx) error {
	accountID := middleware.GetUserID(c)
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return response.BadRequest(c, "invalid API key ID")
	}

	result, err := h.service.GetAPIKey(accountID, uint(id))
	if err != nil {
		return response.NotFound(c, "API key not found")
	}

	return response.Success(c, result)
}

func (h *Handler) ListAPIKeys(c *fiber.Ctx) error {
	accountID := middleware.GetUserID(c)
	page, _ := strconv.Atoi(c.Query("page", "1"))
	perPage, _ := strconv.Atoi(c.Query("per_page", "20"))

	keys, total, err := h.service.ListAPIKeys(accountID, page, perPage)
	if err != nil {
		return response.InternalError(c, "failed to fetch API keys")
	}

	return response.Paginated(c, keys, total, page, perPage)
}

func (h *Handler) ToggleAPIKey(c *fiber.Ctx) error {
	accountID := middleware.GetUserID(c)
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return response.BadRequest(c, "invalid API key ID")
	}

	if err := h.service.ToggleAPIKey(accountID, uint(id)); err != nil {
		return response.NotFound(c, "API key not found")
	}

	return response.SuccessWithMessage(c, "API key status toggled", nil)
}

func (h *Handler) DeleteAPIKey(c *fiber.Ctx) error {
	accountID := middleware.GetUserID(c)
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return response.BadRequest(c, "invalid API key ID")
	}

	if err := h.service.DeleteAPIKey(accountID, uint(id)); err != nil {
		return response.NotFound(c, "API key not found")
	}

	return response.SuccessWithMessage(c, "API key deleted successfully", nil)
}
