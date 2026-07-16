package auditlogs

import (
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.RouterGroup, handler *Handler, authMiddleware gin.HandlerFunc) {
	auditGroup := router.Group("/audit-logs")
	auditGroup.Use(authMiddleware)
	{
		auditGroup.GET("", handler.ListLogs)
		auditGroup.GET("/my", handler.GetMyLogs)
		auditGroup.GET("/:id", handler.GetLog)
	}
}
