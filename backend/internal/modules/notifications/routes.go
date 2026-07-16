package notifications

import (
	"github.com/gofiber/fiber/v2"
)

func RegisterRoutes(router fiber.Router, handler *Handler, authMiddleware fiber.Handler) {
	notificationsGroup := router.Group("/notifications")
	notificationsGroup.Use(authMiddleware)
	{
		notificationsGroup.Get("", handler.ListNotifications)
		notificationsGroup.Get("/unread-count", handler.GetUnreadCount)
		notificationsGroup.Get("/:id", handler.GetNotification)
		notificationsGroup.Post("/:id/read", handler.MarkAsRead)
		notificationsGroup.Post("/read-all", handler.MarkAllAsRead)
		notificationsGroup.Delete("/:id", handler.DeleteNotification)
	}
}
