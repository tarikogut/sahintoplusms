package sms

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/sahintoplusms/backend/internal/middleware"
	"github.com/sahintoplusms/backend/internal/pkg/response"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) SendSMS(c *fiber.Ctx) error {
	var req SendSMSRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, err.Error())
	}

	accountID := middleware.GetUserID(c)
	result, err := h.service.SendSingleSMS(accountID, req)
	if err != nil {
		return handleServiceError(c, err)
	}

	return response.Created(c, result)
}

func (h *Handler) SendBulkSMS(c *fiber.Ctx) error {
	var req BulkSMSRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, err.Error())
	}

	accountID := middleware.GetUserID(c)
	result, err := h.service.SendBulkSMS(accountID, req)
	if err != nil {
		return handleServiceError(c, err)
	}

	return response.Created(c, result)
}

func (h *Handler) UploadCSV(c *fiber.Ctx) error {
	file, err := c.FormFile("file")
	if err != nil {
		return response.BadRequest(c, "file is required")
	}

	f, err := file.Open()
	if err != nil {
		return response.BadRequest(c, "failed to open uploaded file")
	}
	defer f.Close()

	senderID := c.FormValue("sender_id")
	if senderID == "" {
		return response.BadRequest(c, "sender_id is required")
	}

	accountID := middleware.GetUserID(c)
	result, err := h.service.SendFromCSV(accountID, senderID, f)
	if err != nil {
		return handleServiceError(c, err)
	}

	return response.Created(c, result)
}

func (h *Handler) UploadExcel(c *fiber.Ctx) error {
	file, err := c.FormFile("file")
	if err != nil {
		return response.BadRequest(c, "file is required")
	}

	f, err := file.Open()
	if err != nil {
		return response.BadRequest(c, "failed to open uploaded file")
	}
	defer f.Close()

	senderID := c.FormValue("sender_id")
	if senderID == "" {
		return response.BadRequest(c, "sender_id is required")
	}

	accountID := middleware.GetUserID(c)
	result, err := h.service.SendFromExcel(accountID, senderID, f)
	if err != nil {
		return handleServiceError(c, err)
	}

	return response.Created(c, result)
}

func (h *Handler) ListMessages(c *fiber.Ctx) error {
	accountID := middleware.GetUserID(c)

	filter := MessageListFilter{
		Status:    c.Query("status"),
		StartDate: c.Query("start_date"),
		EndDate:   c.Query("end_date"),
		Recipient: c.Query("recipient"),
	}

	if page, err := strconv.Atoi(c.Query("page", "1")); err == nil {
		filter.Page = page
	}
	if perPage, err := strconv.Atoi(c.Query("per_page", "20")); err == nil {
		filter.PerPage = perPage
	}

	messages, total, err := h.service.GetMessages(accountID, filter)
	if err != nil {
		return response.InternalError(c, "failed to fetch messages")
	}

	perPage := filter.PerPage
	if perPage < 1 {
		perPage = 20
	}
	return response.Paginated(c, messages, total, filter.Page, perPage)
}

func (h *Handler) GetMessageByID(c *fiber.Ctx) error {
	accountID := middleware.GetUserID(c)
	messageID, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return response.BadRequest(c, "invalid message ID")
	}

	result, err := h.service.GetMessageByID(accountID, uint(messageID))
	if err != nil {
		return handleServiceError(c, err)
	}

	return response.Success(c, result)
}

func (h *Handler) RetryMessage(c *fiber.Ctx) error {
	accountID := middleware.GetUserID(c)
	messageID, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return response.BadRequest(c, "invalid message ID")
	}

	if err := h.service.RetryFailed(accountID, uint(messageID)); err != nil {
		return handleServiceError(c, err)
	}

	return response.SuccessWithMessage(c, "message queued for retry", nil)
}

func (h *Handler) CancelScheduled(c *fiber.Ctx) error {
	accountID := middleware.GetUserID(c)
	messageID, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return response.BadRequest(c, "invalid message ID")
	}

	if err := h.service.CancelScheduled(accountID, uint(messageID)); err != nil {
		return handleServiceError(c, err)
	}

	return response.SuccessWithMessage(c, "scheduled message cancelled", nil)
}

func (h *Handler) EstimateSMS(c *fiber.Ctx) error {
	var req SMSEstimateRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, err.Error())
	}

	result, err := h.service.EstimateSMS(req)
	if err != nil {
		return handleServiceError(c, err)
	}

	return response.Success(c, result)
}

func (h *Handler) GetStats(c *fiber.Ctx) error {
	accountID := middleware.GetUserID(c)

	stats, err := h.service.GetStats(accountID)
	if err != nil {
		return response.InternalError(c, "failed to fetch stats")
	}

	return response.Success(c, stats)
}

func (h *Handler) GetDailyStats(c *fiber.Ctx) error {
	accountID := middleware.GetUserID(c)
	date := c.Query("date")
	if date == "" {
		return response.BadRequest(c, "date parameter is required")
	}

	stats, cost, err := h.service.GetDailyStats(accountID, date)
	if err != nil {
		return handleServiceError(c, err)
	}

	return response.Success(c, fiber.Map{"stats": stats, "total_cost": cost})
}

func (h *Handler) GetMonthlyStats(c *fiber.Ctx) error {
	accountID := middleware.GetUserID(c)
	year, err := strconv.Atoi(c.Query("year"))
	if err != nil {
		return response.BadRequest(c, "invalid year")
	}
	month, err := strconv.Atoi(c.Query("month"))
	if err != nil {
		return response.BadRequest(c, "invalid month")
	}

	stats, err := h.service.GetMonthlyStats(accountID, year, month)
	if err != nil {
		return handleServiceError(c, err)
	}

	return response.Success(c, stats)
}

func (h *Handler) ListBatches(c *fiber.Ctx) error {
	accountID := middleware.GetUserID(c)
	page, _ := strconv.Atoi(c.Query("page", "1"))
	perPage, _ := strconv.Atoi(c.Query("per_page", "20"))

	batches, total, err := h.service.GetBatches(accountID, page, perPage)
	if err != nil {
		return response.InternalError(c, "failed to fetch batches")
	}

	return response.Paginated(c, batches, total, page, perPage)
}

func handleServiceError(c *fiber.Ctx, err error) error {
	switch err.Error() {
	case "record not found":
		return response.NotFound(c, "record not found")
	case "invalid sender ID":
		return response.BadRequest(c, "invalid or unauthorized sender ID")
	case "insufficient balance":
		return response.BadRequest(c, "insufficient wallet balance")
	case "route not found":
		return response.BadRequest(c, "no route found for this phone number")
	case "batch has no recipients":
		return response.BadRequest(c, "batch must have at least one recipient")
	case "message cannot be cancelled":
		return response.BadRequest(c, "message cannot be cancelled in its current state")
	case "message not found or cannot be cancelled":
		return response.NotFound(c, "message not found or cannot be cancelled")
	default:
		if err != nil {
			return response.InternalError(c, err.Error())
		}
		return response.InternalError(c, "internal server error")
	}
}

func (h *Handler) GetDeliveryReports(c *fiber.Ctx) error {
	accountID := middleware.GetUserID(c)
	messageID, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return response.BadRequest(c, "invalid message ID")
	}

	result, err := h.service.GetDeliveryReports(accountID, uint(messageID))
	if err != nil {
		return handleServiceError(c, err)
	}

	return response.Success(c, result)
}
