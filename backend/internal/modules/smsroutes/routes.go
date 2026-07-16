package smsroutes

import (
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.RouterGroup, handler *Handler, authMiddleware gin.HandlerFunc) {
	routesGroup := router.Group("/sms-routes")
	routesGroup.Use(authMiddleware)
	{
		routesGroup.GET("", handler.ListRoutes)
		routesGroup.GET("/:id", handler.GetRoute)
		routesGroup.POST("", handler.CreateRoute)
		routesGroup.PUT("/:id", handler.UpdateRoute)
		routesGroup.DELETE("/:id", handler.DeleteRoute)
	}
}
