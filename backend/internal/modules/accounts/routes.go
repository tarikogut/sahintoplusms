package accounts

import "github.com/gin-gonic/gin"

func RegisterRoutes(router *gin.RouterGroup, handler *Handler) {
	accounts := router.Group("/accounts")
	{
		accounts.GET("", handler.ListAccounts)
		accounts.POST("", handler.CreateAccount)
		accounts.GET("/tree", handler.GetAccountTree)
		accounts.GET("/:id", handler.GetAccount)
		accounts.PUT("/:id", handler.UpdateAccount)
		accounts.DELETE("/:id", handler.DeleteAccount)
		accounts.GET("/:id/users", handler.GetAccountUsers)
	}
}
