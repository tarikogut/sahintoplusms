package pricing

import (
	"strconv"

	"github.com/gin-gonic/gin"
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

func (h *Handler) CreatePlan(c *gin.Context) {
	role := middleware.GetUserRole(c)
	if role != string(models.RoleAdmin) && role != string(models.RoleAnaBayi) {
		response.Forbidden(c, "admin or anabAYI access required")
		return
	}

	var req CreatePricingPlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	result, err := h.service.CreatePlan(req)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}

	response.Created(c, result)
}

func (h *Handler) GetPlan(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "invalid plan ID")
		return
	}

	result, err := h.service.GetPlan(uint(id))
	if err != nil {
		response.NotFound(c, "plan not found")
		return
	}

	response.Success(c, result)
}

func (h *Handler) UpdatePlan(c *gin.Context) {
	role := middleware.GetUserRole(c)
	if role != string(models.RoleAdmin) && role != string(models.RoleAnaBayi) {
		response.Forbidden(c, "admin or anabAYI access required")
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "invalid plan ID")
		return
	}

	var req UpdatePricingPlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	result, err := h.service.UpdatePlan(uint(id), req)
	if err != nil {
		response.NotFound(c, "plan not found")
		return
	}

	response.Success(c, result)
}

func (h *Handler) DeletePlan(c *gin.Context) {
	role := middleware.GetUserRole(c)
	if role != string(models.RoleAdmin) && role != string(models.RoleAnaBayi) {
		response.Forbidden(c, "admin or anabAYI access required")
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "invalid plan ID")
		return
	}

	if err := h.service.DeletePlan(uint(id)); err != nil {
		response.NotFound(c, "plan not found")
		return
	}

	response.SuccessWithMessage(c, "plan deleted successfully", nil)
}

func (h *Handler) ListPlans(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	perPage, _ := strconv.Atoi(c.DefaultQuery("per_page", "20"))

	plans, total, err := h.service.ListPlans(page, perPage)
	if err != nil {
		response.InternalError(c, "failed to fetch plans")
		return
	}

	response.Paginated(c, plans, total, page, perPage)
}

func (h *Handler) AssignPlan(c *gin.Context) {
	role := middleware.GetUserRole(c)
	if role != string(models.RoleAdmin) && role != string(models.RoleAnaBayi) {
		response.Forbidden(c, "admin or anabAYI access required")
		return
	}

	var req AssignPlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	result, err := h.service.AssignPlan(req)
	if err != nil {
		handleError(c, err)
		return
	}

	response.Created(c, result)
}

func (h *Handler) GetAccountPricing(c *gin.Context) {
	accountID := middleware.GetUserID(c)

	result, err := h.service.GetAccountPricing(accountID)
	if err != nil {
		response.NotFound(c, "no pricing assigned")
		return
	}

	response.Success(c, result)
}

func (h *Handler) RemoveAccountPricing(c *gin.Context) {
	role := middleware.GetUserRole(c)
	if role != string(models.RoleAdmin) && role != string(models.RoleAnaBayi) {
		response.Forbidden(c, "admin or anabAYI access required")
		return
	}

	accountID, _ := strconv.ParseUint(c.Param("account_id"), 10, 32)
	planID, _ := strconv.ParseUint(c.Param("plan_id"), 10, 32)

	if err := h.service.RemoveAccountPricing(uint(accountID), uint(planID)); err != nil {
		response.NotFound(c, "pricing not found")
		return
	}

	response.SuccessWithMessage(c, "pricing removed successfully", nil)
}

func (h *Handler) ListAccountPricings(c *gin.Context) {
	role := middleware.GetUserRole(c)
	if role != string(models.RoleAdmin) && role != string(models.RoleAnaBayi) {
		response.Forbidden(c, "admin or anabAYI access required")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	perPage, _ := strconv.Atoi(c.DefaultQuery("per_page", "20"))

	pricings, total, err := h.service.ListAccountPricings(page, perPage)
	if err != nil {
		response.InternalError(c, "failed to fetch account pricings")
		return
	}

	response.Paginated(c, pricings, total, page, perPage)
}

func handleError(c *gin.Context, err error) {
	switch err.Error() {
	case "record not found":
		response.NotFound(c, "not found")
	default:
		response.InternalError(c, err.Error())
	}
}
