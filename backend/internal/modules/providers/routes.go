package providers

import (
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.RouterGroup, handler *Handler, authMiddleware gin.HandlerFunc) {
	providersGroup := router.Group("/providers")
	providersGroup.Use(authMiddleware)
	{
		providersGroup.GET("", handler.ListProviders)
		providersGroup.GET("/:id", handler.GetProvider)
		providersGroup.POST("", handler.CreateProvider)
		providersGroup.PUT("/:id", handler.UpdateProvider)
		providersGroup.DELETE("/:id", handler.DeleteProvider)
	}
}
