package templates

import (
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.RouterGroup, handler *Handler, authMiddleware gin.HandlerFunc) {
	templatesGroup := router.Group("/templates")
	templatesGroup.Use(authMiddleware)
	{
		templatesGroup.POST("", handler.CreateTemplate)
		templatesGroup.GET("", handler.ListTemplates)
		templatesGroup.GET("/:id", handler.GetTemplate)
		templatesGroup.PUT("/:id", handler.UpdateTemplate)
		templatesGroup.DELETE("/:id", handler.DeleteTemplate)
	}
}
