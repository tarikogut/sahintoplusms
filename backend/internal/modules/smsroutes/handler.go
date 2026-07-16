package smsroutes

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

func (h *Handler) CreateRoute(c *gin.Context) {
	role := middleware.GetUserRole(c)
	if role != string(models.RoleAdmin) && role != string(models.RoleAnaBayi) {
		response.Forbidden(c, "admin or anabAYI access required")
		return
	}

	var req CreateRouteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	result, err := h.service.CreateRoute(req)
	if err != nil {
		handleError(c, err)
		return
	}

	response.Created(c, result)
}

func (h *Handler) GetRoute(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "invalid route ID")
		return
	}

	result, err := h.service.GetRoute(uint(id))
	if err != nil {
		handleError(c, err)
		return
	}

	response.Success(c, result)
}

func (h *Handler) UpdateRoute(c *gin.Context) {
	role := middleware.GetUserRole(c)
	if role != string(models.RoleAdmin) && role != string(models.RoleAnaBayi) {
		response.Forbidden(c, "admin or anabAYI access required")
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "invalid route ID")
		return
	}

	var req UpdateRouteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	result, err := h.service.UpdateRoute(uint(id), req)
	if err != nil {
		handleError(c, err)
		return
	}

	response.Success(c, result)
}

func (h *Handler) DeleteRoute(c *gin.Context) {
	role := middleware.GetUserRole(c)
	if role != string(models.RoleAdmin) && role != string(models.RoleAnaBayi) {
		response.Forbidden(c, "admin or anabAYI access required")
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "invalid route ID")
		return
	}

	if err := h.service.DeleteRoute(uint(id)); err != nil {
		handleError(c, err)
		return
	}

	response.SuccessWithMessage(c, "route deleted successfully", nil)
}

func (h *Handler) ListRoutes(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	perPage, _ := strconv.Atoi(c.DefaultQuery("per_page", "20"))

	routes, total, err := h.service.ListRoutes(page, perPage)
	if err != nil {
		response.InternalError(c, "failed to fetch routes")
		return
	}

	response.Paginated(c, routes, total, page, perPage)
}

func handleError(c *gin.Context, err error) {
	switch err.Error() {
	case "record not found":
		response.NotFound(c, "route not found")
	case "provider not found":
		response.NotFound(c, "provider not found")
	case "invalid input":
		response.BadRequest(c, "invalid input")
	default:
		response.InternalError(c, err.Error())
	}
}
