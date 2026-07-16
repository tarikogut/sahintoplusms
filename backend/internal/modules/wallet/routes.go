package wallet

import "github.com/gofiber/fiber/v2"

func RegisterRoutes(router fiber.Router, handler *Handler) {
	wallet := router.Group("/wallet")
	wallet.Get("", handler.GetBalance)
	wallet.Post("/transfer", handler.TransferCredits)
	wallet.Post("/topup", handler.TopUpCredits)
	wallet.Get("/transactions", handler.ListTransactions)
	wallet.Get("/transactions/:id", handler.GetTransaction)
}
