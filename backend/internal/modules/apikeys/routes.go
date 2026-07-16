package apikeys

import (
	"github.com/gofiber/fiber/v2"
)

func RegisterRoutes(router fiber.Router, handler *Handler, authMiddleware fiber.Handler) {
	apiKeysGroup := router.Group("/api-keys")
	apiKeysGroup.Use(authMiddleware)
	{
		apiKeysGroup.Post("", handler.CreateAPIKey)
		apiKeysGroup.Get("", handler.ListAPIKeys)
		apiKeysGroup.Get("/:id", handler.GetAPIKey)
		apiKeysGroup.Post("/:id/toggle", handler.ToggleAPIKey)
		apiKeysGroup.Delete("/:id", handler.DeleteAPIKey)
	}
}
