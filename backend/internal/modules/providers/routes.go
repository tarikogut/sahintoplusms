package providers

import (
	"github.com/gofiber/fiber/v2"
)

func RegisterRoutes(router fiber.Router, handler *Handler, authMiddleware fiber.Handler) {
	providersGroup := router.Group("/providers")
	providersGroup.Use(authMiddleware)
	{
		providersGroup.Get("", handler.ListProviders)
		providersGroup.Get("/:id", handler.GetProvider)
		providersGroup.Post("", handler.CreateProvider)
		providersGroup.Put("/:id", handler.UpdateProvider)
		providersGroup.Delete("/:id", handler.DeleteProvider)
	}
}
