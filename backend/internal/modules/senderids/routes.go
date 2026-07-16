package senderids

import (
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.RouterGroup, handler *Handler, authMiddleware gin.HandlerFunc) {
	senderIDsGroup := router.Group("/sender-ids")
	senderIDsGroup.Use(authMiddleware)
	{
		senderIDsGroup.POST("", handler.CreateSenderID)
		senderIDsGroup.GET("", handler.ListSenderIDs)
		senderIDsGroup.GET("/all", handler.ListAllSenderIDs)
		senderIDsGroup.GET("/:id", handler.GetSenderID)
		senderIDsGroup.POST("/:id/approve", handler.ApproveSenderID)
		senderIDsGroup.DELETE("/:id", handler.DeleteSenderID)
	}
}
