package notifications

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

func (h *Handler) ListNotifications(c *gin.Context) {
	accountID := middleware.GetUserID(c)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	perPage, _ := strconv.Atoi(c.DefaultQuery("per_page", "20"))
	unreadOnly := c.Query("unread_only") == "true"

	notifications, total, err := h.service.ListNotifications(accountID, page, perPage, unreadOnly)
	if err != nil {
		response.InternalError(c, "failed to fetch notifications")
		return
	}

	response.Paginated(c, notifications, total, page, perPage)
}

func (h *Handler) GetNotification(c *gin.Context) {
	accountID := middleware.GetUserID(c)
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "invalid notification ID")
		return
	}

	notification, err := h.service.GetNotification(uint(id))
	if err != nil {
		response.NotFound(c, "notification not found")
		return
	}

	if notification.UserID != accountID {
		response.NotFound(c, "notification not found")
		return
	}

	response.Success(c, notification)
}

func (h *Handler) MarkAsRead(c *gin.Context) {
	accountID := middleware.GetUserID(c)
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "invalid notification ID")
		return
	}

	if err := h.service.MarkAsRead(uint(id), accountID); err != nil {
		response.NotFound(c, "notification not found")
		return
	}

	response.SuccessWithMessage(c, "notification marked as read", nil)
}

func (h *Handler) MarkAllAsRead(c *gin.Context) {
	accountID := middleware.GetUserID(c)

	if err := h.service.MarkAllAsRead(accountID); err != nil {
		response.InternalError(c, "failed to mark notifications as read")
		return
	}

	response.SuccessWithMessage(c, "all notifications marked as read", nil)
}

func (h *Handler) DeleteNotification(c *gin.Context) {
	accountID := middleware.GetUserID(c)
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "invalid notification ID")
		return
	}

	if err := h.service.DeleteNotification(uint(id), accountID); err != nil {
		response.NotFound(c, "notification not found")
		return
	}

	response.SuccessWithMessage(c, "notification deleted successfully", nil)
}

func (h *Handler) GetUnreadCount(c *gin.Context) {
	accountID := middleware.GetUserID(c)
	count := h.service.GetUnreadCount(accountID)
	response.Success(c, gin.H{"unread_count": count})
}
