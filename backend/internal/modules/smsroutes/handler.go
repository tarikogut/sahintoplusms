package smsroutes

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/sahintoplusms/backend/internal/middleware"
	"github.com/sahintoplusms/backend/internal/models"
	"github.com/sahintoplusms/backend/internal/pkg/response"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) CreateRoute(c *fiber.Ctx) error {
	role := middleware.GetUserRole(c)
	if role != string(models.RoleAdmin) && role != string(models.RoleAnaBayi) {
		return response.Forbidden(c, "admin or anabAYI access required")
	}

	var req CreateRouteRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, err.Error())
	}

	result, err := h.service.CreateRoute(req)
	if err != nil {
		return handleError(c, err)
	}

	return response.Created(c, result)
}

func (h *Handler) GetRoute(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return response.BadRequest(c, "invalid route ID")
	}

	result, err := h.service.GetRoute(uint(id))
	if err != nil {
		return handleError(c, err)
	}

	return response.Success(c, result)
}

func (h *Handler) UpdateRoute(c *fiber.Ctx) error {
	role := middleware.GetUserRole(c)
	if role != string(models.RoleAdmin) && role != string(models.RoleAnaBayi) {
		return response.Forbidden(c, "admin or anabAYI access required")
	}

	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return response.BadRequest(c, "invalid route ID")
	}

	var req UpdateRouteRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, err.Error())
	}

	result, err := h.service.UpdateRoute(uint(id), req)
	if err != nil {
		return handleError(c, err)
	}

	return response.Success(c, result)
}

func (h *Handler) DeleteRoute(c *fiber.Ctx) error {
	role := middleware.GetUserRole(c)
	if role != string(models.RoleAdmin) && role != string(models.RoleAnaBayi) {
		return response.Forbidden(c, "admin or anabAYI access required")
	}

	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return response.BadRequest(c, "invalid route ID")
	}

	if err := h.service.DeleteRoute(uint(id)); err != nil {
		return handleError(c, err)
	}

	return response.SuccessWithMessage(c, "route deleted successfully", nil)
}

func (h *Handler) ListRoutes(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	perPage, _ := strconv.Atoi(c.Query("per_page", "20"))

	routes, total, err := h.service.ListRoutes(page, perPage)
	if err != nil {
		return response.InternalError(c, "failed to fetch routes")
	}

	return response.Paginated(c, routes, total, page, perPage)
}

func handleError(c *fiber.Ctx, err error) error {
	switch err.Error() {
	case "record not found":
		return response.NotFound(c, "route not found")
	case "provider not found":
		return response.NotFound(c, "provider not found")
	case "invalid input":
		return response.BadRequest(c, "invalid input")
	default:
		return response.InternalError(c, err.Error())
	}
}
