package notifications

import (
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.RouterGroup, handler *Handler, authMiddleware gin.HandlerFunc) {
	notificationsGroup := router.Group("/notifications")
	notificationsGroup.Use(authMiddleware)
	{
		notificationsGroup.GET("", handler.ListNotifications)
		notificationsGroup.GET("/unread-count", handler.GetUnreadCount)
		notificationsGroup.GET("/:id", handler.GetNotification)
		notificationsGroup.POST("/:id/read", handler.MarkAsRead)
		notificationsGroup.POST("/read-all", handler.MarkAllAsRead)
		notificationsGroup.DELETE("/:id", handler.DeleteNotification)
	}
}
