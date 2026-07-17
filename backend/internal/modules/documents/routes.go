package documents

import (
	"github.com/gofiber/fiber/v2"
	"github.com/sahintoplusms/backend/internal/middleware"
)

func RegisterRoutes(router fiber.Router, handler *Handler, authMiddleware fiber.Handler) {
	docs := router.Group("/documents")
	docs.Use(authMiddleware)
	{
		docs.Post("", handler.CreateDocument)
		docs.Get("/my", handler.ListMyDocuments)
		docs.Get("/:id", handler.GetDocument)
		docs.Delete("/:id", handler.DeleteDocument)

		adminDocs := docs.Group("")
		adminDocs.Use(middleware.RequireAdmin())
		{
			adminDocs.Get("/all", handler.ListAllDocuments)
			adminDocs.Get("/pending-count", handler.GetPendingCount)
			adminDocs.Post("/:id/approve", handler.ApproveDocument)
			adminDocs.Post("/:id/reject", handler.RejectDocument)
		}
	}
}
