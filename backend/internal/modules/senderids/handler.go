package senderids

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

func (h *Handler) CreateSenderID(c *fiber.Ctx) error {
	var req CreateSenderIDRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, err.Error())
	}

	accountID := middleware.GetUserID(c)
	result, err := h.service.CreateSenderID(accountID, req)
	if err != nil {
		return handleError(c, err)
	}

	return response.Created(c, result)
}

func (h *Handler) GetSenderID(c *fiber.Ctx) error {
	accountID := middleware.GetUserID(c)
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return response.BadRequest(c, "invalid sender ID")
	}

	result, err := h.service.GetSenderID(accountID, uint(id))
	if err != nil {
		return handleError(c, err)
	}

	return response.Success(c, result)
}

func (h *Handler) ListSenderIDs(c *fiber.Ctx) error {
	accountID := middleware.GetUserID(c)
	page, _ := strconv.Atoi(c.Query("page", "1"))
	perPage, _ := strconv.Atoi(c.Query("per_page", "20"))

	senderIDs, total, err := h.service.ListSenderIDs(accountID, page, perPage)
	if err != nil {
		return response.InternalError(c, "failed to fetch sender IDs")
	}

	return response.Paginated(c, senderIDs, total, page, perPage)
}

func (h *Handler) ListAllSenderIDs(c *fiber.Ctx) error {
	role := middleware.GetUserRole(c)
	if role != string(models.RoleAdmin) && role != string(models.RoleAnaBayi) {
		return response.Forbidden(c, "admin or anabAYI access required")
	}

	page, _ := strconv.Atoi(c.Query("page", "1"))
	perPage, _ := strconv.Atoi(c.Query("per_page", "20"))

	senderIDs, total, err := h.service.ListAllSenderIDs(page, perPage)
	if err != nil {
		return response.InternalError(c, "failed to fetch sender IDs")
	}

	return response.Paginated(c, senderIDs, total, page, perPage)
}

func (h *Handler) ApproveSenderID(c *fiber.Ctx) error {
	role := middleware.GetUserRole(c)
	if role != string(models.RoleAdmin) && role != string(models.RoleAnaBayi) {
		return response.Forbidden(c, "admin or anabAYI access required")
	}

	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return response.BadRequest(c, "invalid sender ID")
	}

	var req ApproveRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, err.Error())
	}

	if err := h.service.ApproveSenderID(uint(id), req); err != nil {
		return handleError(c, err)
	}

	return response.SuccessWithMessage(c, "sender ID updated successfully", nil)
}

func (h *Handler) DeleteSenderID(c *fiber.Ctx) error {
	accountID := middleware.GetUserID(c)
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return response.BadRequest(c, "invalid sender ID")
	}

	if err := h.service.DeleteSenderID(accountID, uint(id)); err != nil {
		return handleError(c, err)
	}

	return response.SuccessWithMessage(c, "sender ID deleted successfully", nil)
}

func handleError(c *fiber.Ctx, err error) error {
	switch err.Error() {
	case "record not found":
		return response.NotFound(c, "sender ID not found")
	case "record already exists":
		return response.Conflict(c, "sender ID already exists")
	case "invalid input":
		return response.BadRequest(c, "invalid input")
	default:
		return response.InternalError(c, err.Error())
	}
}
