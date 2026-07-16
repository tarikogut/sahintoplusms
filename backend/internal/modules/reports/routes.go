package reports

import (
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.RouterGroup, handler *Handler, authMiddleware gin.HandlerFunc) {
	reportsGroup := router.Group("/reports")
	reportsGroup.Use(authMiddleware)
	{
		reportsGroup.GET("/sms", handler.GetSMSReport)
		reportsGroup.GET("/sms/my", handler.GetMySMSReport)
		reportsGroup.GET("/delivery", handler.GetDeliveryReports)
		reportsGroup.GET("/balance", handler.GetBalanceReports)
		reportsGroup.GET("/transfers", handler.GetTransferReports)
		reportsGroup.GET("/overview", handler.GetOverviewReport)
	}
}
