package sms

import "github.com/gofiber/fiber/v2"

func RegisterRoutes(router fiber.Router, handler *Handler, authMiddleware fiber.Handler) {
	smsGroup := router.Group("/sms")
	smsGroup.Use(authMiddleware)

	smsGroup.Post("/send", handler.SendSMS)
	smsGroup.Post("/bulk", handler.SendBulkSMS)
	smsGroup.Post("/upload/excel", handler.UploadExcel)
	smsGroup.Post("/upload/csv", handler.UploadCSV)
	smsGroup.Get("/messages", handler.ListMessages)
	smsGroup.Get("/messages/:id", handler.GetMessageByID)
	smsGroup.Post("/messages/:id/retry", handler.RetryMessage)
	smsGroup.Delete("/scheduled/:id", handler.CancelScheduled)
	smsGroup.Get("/estimate", handler.EstimateSMS)
	smsGroup.Get("/stats", handler.GetStats)
	smsGroup.Get("/stats/daily", handler.GetDailyStats)
	smsGroup.Get("/stats/monthly", handler.GetMonthlyStats)
	smsGroup.Get("/batches", handler.ListBatches)
	smsGroup.Get("/delivery-reports/:id", handler.GetDeliveryReports)
}
