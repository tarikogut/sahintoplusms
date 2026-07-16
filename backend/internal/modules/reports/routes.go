package reports

import (
	"github.com/gofiber/fiber/v2"
)

func RegisterRoutes(router fiber.Router, handler *Handler, authMiddleware fiber.Handler) {
	reportsGroup := router.Group("/reports")
	reportsGroup.Use(authMiddleware)
	{
		reportsGroup.Get("/sms", handler.GetSMSReport)
		reportsGroup.Get("/sms/my", handler.GetMySMSReport)
		reportsGroup.Get("/delivery", handler.GetDeliveryReports)
		reportsGroup.Get("/balance", handler.GetBalanceReports)
		reportsGroup.Get("/transfers", handler.GetTransferReports)
		reportsGroup.Get("/overview", handler.GetOverviewReport)
	}
}
