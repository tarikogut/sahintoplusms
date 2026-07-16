package auditlogs

import (
	"github.com/gofiber/fiber/v2"
)

func RegisterRoutes(router fiber.Router, handler *Handler, authMiddleware fiber.Handler) {
	auditGroup := router.Group("/audit-logs")
	auditGroup.Use(authMiddleware)
	{
		auditGroup.Get("", handler.ListLogs)
		auditGroup.Get("/my", handler.GetMyLogs)
		auditGroup.Get("/:id", handler.GetLog)
	}
}
