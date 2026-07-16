package sms

import (
	"github.com/gin-gonic/gin"
	"github.com/sahintoplusms/backend/internal/middleware"
)

func RegisterRoutes(router *gin.RouterGroup, handler *Handler, authMiddleware gin.HandlerFunc) {
	smsGroup := router.Group("/sms")
	smsGroup.Use(authMiddleware)
	{
		smsGroup.POST("/send", handler.SendSMS)
		smsGroup.POST("/bulk", handler.SendBulkSMS)
		smsGroup.POST("/upload/excel", handler.UploadExcel)
		smsGroup.POST("/upload/csv", handler.UploadCSV)
		smsGroup.GET("/messages", handler.ListMessages)
		smsGroup.GET("/messages/:id", handler.GetMessageByID)
		smsGroup.POST("/messages/:id/retry", handler.RetryMessage)
		smsGroup.DELETE("/scheduled/:id", handler.CancelScheduled)
		smsGroup.GET("/estimate", handler.EstimateSMS)
		smsGroup.GET("/stats", handler.GetStats)
		smsGroup.GET("/stats/daily", handler.GetDailyStats)
		smsGroup.GET("/stats/monthly", handler.GetMonthlyStats)
		smsGroup.GET("/batches", handler.ListBatches)
		smsGroup.GET("/delivery-reports/:id", handler.GetDeliveryReports)
	}

	_ = middleware.RoleMiddleware
}
