package smsroutes

import (
	"github.com/gofiber/fiber/v2"
)

func RegisterRoutes(router fiber.Router, handler *Handler, authMiddleware fiber.Handler) {
	routesGroup := router.Group("/sms-routes")
	routesGroup.Use(authMiddleware)
	{
		routesGroup.Get("", handler.ListRoutes)
		routesGroup.Get("/:id", handler.GetRoute)
		routesGroup.Post("", handler.CreateRoute)
		routesGroup.Put("/:id", handler.UpdateRoute)
		routesGroup.Delete("/:id", handler.DeleteRoute)
	}
}
