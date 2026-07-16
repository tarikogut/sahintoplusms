package phonebook

import "github.com/gofiber/fiber/v2"

func RegisterRoutes(router fiber.Router, handler *Handler, authMiddleware fiber.Handler) {
	phonebookGroup := router.Group("/phonebook")
	phonebookGroup.Use(authMiddleware)

	phonebookGroup.Post("/contacts", handler.CreateContact)
	phonebookGroup.Get("/contacts", handler.ListContacts)
	phonebookGroup.Get("/contacts/search", handler.SearchContacts)
	phonebookGroup.Get("/contacts/:id", handler.GetContact)
	phonebookGroup.Put("/contacts/:id", handler.UpdateContact)
	phonebookGroup.Delete("/contacts/:id", handler.DeleteContact)
	phonebookGroup.Post("/import", handler.ImportContacts)
	phonebookGroup.Get("/export", handler.ExportContacts)

	phonebookGroup.Post("/groups", handler.CreateGroup)
	phonebookGroup.Get("/groups", handler.ListGroups)
	phonebookGroup.Get("/groups/:id", handler.GetGroup)
	phonebookGroup.Put("/groups/:id", handler.UpdateGroup)
	phonebookGroup.Delete("/groups/:id", handler.DeleteGroup)
}
