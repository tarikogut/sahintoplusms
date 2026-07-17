package senderids

import (
	"github.com/gofiber/fiber/v2"
	"github.com/sahintoplusms/backend/internal/middleware"
)

func RegisterRoutes(router fiber.Router, handler *Handler, authMiddleware fiber.Handler) {
	senderIDsGroup := router.Group("/sender-ids")
	senderIDsGroup.Use(authMiddleware)
	senderIDsGroup.Use(middleware.RequireAdmin())
	{
		senderIDsGroup.Post("", handler.CreateSenderID)
		senderIDsGroup.Get("", handler.ListSenderIDs)
		senderIDsGroup.Get("/all", handler.ListAllSenderIDs)
		senderIDsGroup.Get("/:id", handler.GetSenderID)
		senderIDsGroup.Post("/:id/approve", handler.ApproveSenderID)
		senderIDsGroup.Delete("/:id", handler.DeleteSenderID)
	}
}
