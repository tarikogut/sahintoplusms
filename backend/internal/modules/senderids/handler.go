package senderids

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

func (h *Handler) CreateSenderID(c *gin.Context) {
	var req CreateSenderIDRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	accountID := middleware.GetUserID(c)
	result, err := h.service.CreateSenderID(accountID, req)
	if err != nil {
		handleError(c, err)
		return
	}

	response.Created(c, result)
}

func (h *Handler) GetSenderID(c *gin.Context) {
	accountID := middleware.GetUserID(c)
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "invalid sender ID")
		return
	}

	result, err := h.service.GetSenderID(accountID, uint(id))
	if err != nil {
		handleError(c, err)
		return
	}

	response.Success(c, result)
}

func (h *Handler) ListSenderIDs(c *gin.Context) {
	accountID := middleware.GetUserID(c)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	perPage, _ := strconv.Atoi(c.DefaultQuery("per_page", "20"))

	senderIDs, total, err := h.service.ListSenderIDs(accountID, page, perPage)
	if err != nil {
		response.InternalError(c, "failed to fetch sender IDs")
		return
	}

	response.Paginated(c, senderIDs, total, page, perPage)
}

func (h *Handler) ListAllSenderIDs(c *gin.Context) {
	role := middleware.GetUserRole(c)
	if role != string(models.RoleAdmin) && role != string(models.RoleAnaBayi) {
		response.Forbidden(c, "admin or anabAYI access required")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	perPage, _ := strconv.Atoi(c.DefaultQuery("per_page", "20"))

	senderIDs, total, err := h.service.ListAllSenderIDs(page, perPage)
	if err != nil {
		response.InternalError(c, "failed to fetch sender IDs")
		return
	}

	response.Paginated(c, senderIDs, total, page, perPage)
}

func (h *Handler) ApproveSenderID(c *gin.Context) {
	role := middleware.GetUserRole(c)
	if role != string(models.RoleAdmin) && role != string(models.RoleAnaBayi) {
		response.Forbidden(c, "admin or anabAYI access required")
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "invalid sender ID")
		return
	}

	var req ApproveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	if err := h.service.ApproveSenderID(uint(id), req); err != nil {
		handleError(c, err)
		return
	}

	response.SuccessWithMessage(c, "sender ID updated successfully", nil)
}

func (h *Handler) DeleteSenderID(c *gin.Context) {
	accountID := middleware.GetUserID(c)
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "invalid sender ID")
		return
	}

	if err := h.service.DeleteSenderID(accountID, uint(id)); err != nil {
		handleError(c, err)
		return
	}

	response.SuccessWithMessage(c, "sender ID deleted successfully", nil)
}

func handleError(c *gin.Context, err error) {
	switch err.Error() {
	case "record not found":
		response.NotFound(c, "sender ID not found")
	case "record already exists":
		response.Conflict(c, "sender ID already exists")
	case "invalid input":
		response.BadRequest(c, "invalid input")
	default:
		response.InternalError(c, err.Error())
	}
}
