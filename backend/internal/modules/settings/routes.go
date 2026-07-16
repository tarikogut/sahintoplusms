package settings

import (
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.RouterGroup, handler *Handler, authMiddleware gin.HandlerFunc) {
	settingsGroup := router.Group("/settings")
	settingsGroup.Use(authMiddleware)
	{
		settingsGroup.GET("", handler.ListSettings)
		settingsGroup.GET("/:id", handler.GetSetting)
		settingsGroup.GET("/key/:key", handler.GetSettingByKey)
		settingsGroup.GET("/category/:category", handler.GetSettingsByCategory)
		settingsGroup.POST("", handler.CreateSetting)
		settingsGroup.PUT("/:id", handler.UpdateSetting)
		settingsGroup.DELETE("/:id", handler.DeleteSetting)
	}
}
