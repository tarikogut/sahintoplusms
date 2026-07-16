package accounts

import "github.com/gofiber/fiber/v2"

func RegisterRoutes(router fiber.Router, handler *Handler) {
	accounts := router.Group("/accounts")

	accounts.Get("", handler.ListAccounts)
	accounts.Post("", handler.CreateAccount)
	accounts.Get("/tree", handler.GetAccountTree)
	accounts.Get("/:id", handler.GetAccount)
	accounts.Put("/:id", handler.UpdateAccount)
	accounts.Delete("/:id", handler.DeleteAccount)
	accounts.Get("/:id/users", handler.GetAccountUsers)
}
