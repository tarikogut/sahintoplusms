package notifications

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

func (h *Handler) ListNotifications(c *fiber.Ctx) error {
	accountID := middleware.GetUserID(c)
	page, _ := strconv.Atoi(c.Query("page", "1"))
	perPage, _ := strconv.Atoi(c.Query("per_page", "20"))
	unreadOnly := c.Query("unread_only") == "true"

	notifications, total, err := h.service.ListNotifications(accountID, page, perPage, unreadOnly)
	if err != nil {
		return response.InternalError(c, "failed to fetch notifications")
	}

	return response.Paginated(c, notifications, total, page, perPage)
}

func (h *Handler) GetNotification(c *fiber.Ctx) error {
	accountID := middleware.GetUserID(c)
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return response.BadRequest(c, "invalid notification ID")
	}

	notification, err := h.service.GetNotification(uint(id))
	if err != nil {
		return response.NotFound(c, "notification not found")
	}

	if notification.UserID != accountID {
		return response.NotFound(c, "notification not found")
	}

	return response.Success(c, notification)
}

func (h *Handler) MarkAsRead(c *fiber.Ctx) error {
	accountID := middleware.GetUserID(c)
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return response.BadRequest(c, "invalid notification ID")
	}

	if err := h.service.MarkAsRead(uint(id), accountID); err != nil {
		return response.NotFound(c, "notification not found")
	}

	return response.SuccessWithMessage(c, "notification marked as read", nil)
}

func (h *Handler) MarkAllAsRead(c *fiber.Ctx) error {
	accountID := middleware.GetUserID(c)

	if err := h.service.MarkAllAsRead(accountID); err != nil {
		return response.InternalError(c, "failed to mark notifications as read")
	}

	return response.SuccessWithMessage(c, "all notifications marked as read", nil)
}

func (h *Handler) DeleteNotification(c *fiber.Ctx) error {
	accountID := middleware.GetUserID(c)
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return response.BadRequest(c, "invalid notification ID")
	}

	if err := h.service.DeleteNotification(uint(id), accountID); err != nil {
		return response.NotFound(c, "notification not found")
	}

	return response.SuccessWithMessage(c, "notification deleted successfully", nil)
}

func (h *Handler) GetUnreadCount(c *fiber.Ctx) error {
	accountID := middleware.GetUserID(c)
	count := h.service.GetUnreadCount(accountID)
	return response.Success(c, fiber.Map{"unread_count": count})
}
