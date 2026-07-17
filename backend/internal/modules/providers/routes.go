package providers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/sahintoplusms/backend/internal/middleware"
)

func RegisterRoutes(router fiber.Router, handler *Handler, authMiddleware fiber.Handler) {
	providersGroup := router.Group("/providers")
	providersGroup.Use(authMiddleware)
	providersGroup.Use(middleware.RequireAdmin())
	{
		providersGroup.Get("", handler.ListProviders)
		providersGroup.Get("/:id", handler.GetProvider)
		providersGroup.Post("", handler.CreateProvider)
		providersGroup.Put("/:id", handler.UpdateProvider)
		providersGroup.Delete("/:id", handler.DeleteProvider)
	}
}
