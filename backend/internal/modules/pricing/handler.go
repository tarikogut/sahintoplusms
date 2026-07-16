package pricing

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

func (h *Handler) CreatePlan(c *fiber.Ctx) error {
	role := middleware.GetUserRole(c)
	if role != string(models.RoleAdmin) && role != string(models.RoleAnaBayi) {
		return response.Forbidden(c, "admin or anabAYI access required")
	}

	var req CreatePricingPlanRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, err.Error())
	}

	result, err := h.service.CreatePlan(req)
	if err != nil {
		return response.InternalError(c, err.Error())
	}

	return response.Created(c, result)
}

func (h *Handler) GetPlan(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return response.BadRequest(c, "invalid plan ID")
	}

	result, err := h.service.GetPlan(uint(id))
	if err != nil {
		return response.NotFound(c, "plan not found")
	}

	return response.Success(c, result)
}

func (h *Handler) UpdatePlan(c *fiber.Ctx) error {
	role := middleware.GetUserRole(c)
	if role != string(models.RoleAdmin) && role != string(models.RoleAnaBayi) {
		return response.Forbidden(c, "admin or anabAYI access required")
	}

	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return response.BadRequest(c, "invalid plan ID")
	}

	var req UpdatePricingPlanRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, err.Error())
	}

	result, err := h.service.UpdatePlan(uint(id), req)
	if err != nil {
		return response.NotFound(c, "plan not found")
	}

	return response.Success(c, result)
}

func (h *Handler) DeletePlan(c *fiber.Ctx) error {
	role := middleware.GetUserRole(c)
	if role != string(models.RoleAdmin) && role != string(models.RoleAnaBayi) {
		return response.Forbidden(c, "admin or anabAYI access required")
	}

	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return response.BadRequest(c, "invalid plan ID")
	}

	if err := h.service.DeletePlan(uint(id)); err != nil {
		return response.NotFound(c, "plan not found")
	}

	return response.SuccessWithMessage(c, "plan deleted successfully", nil)
}

func (h *Handler) ListPlans(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	perPage, _ := strconv.Atoi(c.Query("per_page", "20"))

	plans, total, err := h.service.ListPlans(page, perPage)
	if err != nil {
		return response.InternalError(c, "failed to fetch plans")
	}

	return response.Paginated(c, plans, total, page, perPage)
}

func (h *Handler) AssignPlan(c *fiber.Ctx) error {
	role := middleware.GetUserRole(c)
	if role != string(models.RoleAdmin) && role != string(models.RoleAnaBayi) {
		return response.Forbidden(c, "admin or anabAYI access required")
	}

	var req AssignPlanRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, err.Error())
	}

	result, err := h.service.AssignPlan(req)
	if err != nil {
		return handleError(c, err)
	}

	return response.Created(c, result)
}

func (h *Handler) GetAccountPricing(c *fiber.Ctx) error {
	accountID := middleware.GetUserID(c)

	result, err := h.service.GetAccountPricing(accountID)
	if err != nil {
		return response.NotFound(c, "no pricing assigned")
	}

	return response.Success(c, result)
}

func (h *Handler) RemoveAccountPricing(c *fiber.Ctx) error {
	role := middleware.GetUserRole(c)
	if role != string(models.RoleAdmin) && role != string(models.RoleAnaBayi) {
		return response.Forbidden(c, "admin or anabAYI access required")
	}

	accountID, _ := strconv.ParseUint(c.Params("account_id"), 10, 32)
	planID, _ := strconv.ParseUint(c.Params("plan_id"), 10, 32)

	if err := h.service.RemoveAccountPricing(uint(accountID), uint(planID)); err != nil {
		return response.NotFound(c, "pricing not found")
	}

	return response.SuccessWithMessage(c, "pricing removed successfully", nil)
}

func (h *Handler) ListAccountPricings(c *fiber.Ctx) error {
	role := middleware.GetUserRole(c)
	if role != string(models.RoleAdmin) && role != string(models.RoleAnaBayi) {
		return response.Forbidden(c, "admin or anabAYI access required")
	}

	page, _ := strconv.Atoi(c.Query("page", "1"))
	perPage, _ := strconv.Atoi(c.Query("per_page", "20"))

	pricings, total, err := h.service.ListAccountPricings(page, perPage)
	if err != nil {
		return response.InternalError(c, "failed to fetch account pricings")
	}

	return response.Paginated(c, pricings, total, page, perPage)
}

func handleError(c *fiber.Ctx, err error) error {
	switch err.Error() {
	case "record not found":
		return response.NotFound(c, "not found")
	default:
		return response.InternalError(c, err.Error())
	}
}
