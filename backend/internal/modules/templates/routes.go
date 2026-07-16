package templates

import "github.com/gofiber/fiber/v2"

func RegisterRoutes(router fiber.Router, handler *Handler, authMiddleware fiber.Handler) {
	templatesGroup := router.Group("/templates")
	templatesGroup.Use(authMiddleware)

	templatesGroup.Post("", handler.CreateTemplate)
	templatesGroup.Get("", handler.ListTemplates)
	templatesGroup.Get("/:id", handler.GetTemplate)
	templatesGroup.Put("/:id", handler.UpdateTemplate)
	templatesGroup.Delete("/:id", handler.DeleteTemplate)
}
