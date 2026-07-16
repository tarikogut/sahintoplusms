package wallet

import "github.com/gin-gonic/gin"

func RegisterRoutes(router *gin.RouterGroup, handler *Handler) {
	wallet := router.Group("/wallet")
	{
		wallet.GET("", handler.GetBalance)
		wallet.POST("/transfer", handler.TransferCredits)
		wallet.GET("/transactions", handler.ListTransactions)
		wallet.GET("/transactions/:id", handler.GetTransaction)
	}
}
