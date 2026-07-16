package apikeys

import (
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.RouterGroup, handler *Handler, authMiddleware gin.HandlerFunc) {
	apiKeysGroup := router.Group("/api-keys")
	apiKeysGroup.Use(authMiddleware)
	{
		apiKeysGroup.POST("", handler.CreateAPIKey)
		apiKeysGroup.GET("", handler.ListAPIKeys)
		apiKeysGroup.GET("/:id", handler.GetAPIKey)
		apiKeysGroup.POST("/:id/toggle", handler.ToggleAPIKey)
		apiKeysGroup.DELETE("/:id", handler.DeleteAPIKey)
	}
}
