package settings

import (
	"github.com/gofiber/fiber/v2"
)

func RegisterRoutes(router fiber.Router, handler *Handler, authMiddleware fiber.Handler) {
	settingsGroup := router.Group("/settings")
	settingsGroup.Use(authMiddleware)
	{
		settingsGroup.Get("", handler.ListSettings)
		settingsGroup.Get("/:id", handler.GetSetting)
		settingsGroup.Get("/key/:key", handler.GetSettingByKey)
		settingsGroup.Get("/category/:category", handler.GetSettingsByCategory)
		settingsGroup.Post("", handler.CreateSetting)
		settingsGroup.Put("/:id", handler.UpdateSetting)
		settingsGroup.Delete("/:id", handler.DeleteSetting)
	}
}
