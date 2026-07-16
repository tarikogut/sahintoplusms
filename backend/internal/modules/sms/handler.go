package sms

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/sahintoplusms/backend/internal/middleware"
	"github.com/sahintoplusms/backend/internal/pkg/response"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) SendSMS(c *gin.Context) {
	var req SendSMSRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	accountID := middleware.GetUserID(c)
	result, err := h.service.SendSingleSMS(accountID, req)
	if err != nil {
		handleServiceError(c, err)
		return
	}

	response.Created(c, result)
}

func (h *Handler) SendBulkSMS(c *gin.Context) {
	var req BulkSMSRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	accountID := middleware.GetUserID(c)
	result, err := h.service.SendBulkSMS(accountID, req)
	if err != nil {
		handleServiceError(c, err)
		return
	}

	response.Created(c, result)
}

func (h *Handler) UploadCSV(c *gin.Context) {
	file, _, err := c.Request.FormFile("file")
	if err != nil {
		response.BadRequest(c, "file is required")
		return
	}
	defer file.Close()

	senderID := c.PostForm("sender_id")
	if senderID == "" {
		response.BadRequest(c, "sender_id is required")
		return
	}

	accountID := middleware.GetUserID(c)
	result, err := h.service.SendFromCSV(accountID, senderID, file)
	if err != nil {
		handleServiceError(c, err)
		return
	}

	response.Created(c, result)
}

func (h *Handler) UploadExcel(c *gin.Context) {
	file, _, err := c.Request.FormFile("file")
	if err != nil {
		response.BadRequest(c, "file is required")
		return
	}
	defer file.Close()

	senderID := c.PostForm("sender_id")
	if senderID == "" {
		response.BadRequest(c, "sender_id is required")
		return
	}

	accountID := middleware.GetUserID(c)
	result, err := h.service.SendFromExcel(accountID, senderID, file)
	if err != nil {
		handleServiceError(c, err)
		return
	}

	response.Created(c, result)
}

func (h *Handler) ListMessages(c *gin.Context) {
	accountID := middleware.GetUserID(c)

	filter := MessageListFilter{
		Status:    c.Query("status"),
		StartDate: c.Query("start_date"),
		EndDate:   c.Query("end_date"),
		Recipient: c.Query("recipient"),
	}

	if page, err := strconv.Atoi(c.DefaultQuery("page", "1")); err == nil {
		filter.Page = page
	}
	if perPage, err := strconv.Atoi(c.DefaultQuery("per_page", "20")); err == nil {
		filter.PerPage = perPage
	}

	messages, total, err := h.service.GetMessages(accountID, filter)
	if err != nil {
		response.InternalError(c, "failed to fetch messages")
		return
	}

	perPage := filter.PerPage
	if perPage < 1 {
		perPage = 20
	}
	response.Paginated(c, messages, total, filter.Page, perPage)
}

func (h *Handler) GetMessageByID(c *gin.Context) {
	accountID := middleware.GetUserID(c)
	messageID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "invalid message ID")
		return
	}

	result, err := h.service.GetMessageByID(accountID, uint(messageID))
	if err != nil {
		handleServiceError(c, err)
		return
	}

	response.Success(c, result)
}

func (h *Handler) RetryMessage(c *gin.Context) {
	accountID := middleware.GetUserID(c)
	messageID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "invalid message ID")
		return
	}

	if err := h.service.RetryFailed(accountID, uint(messageID)); err != nil {
		handleServiceError(c, err)
		return
	}

	response.SuccessWithMessage(c, "message queued for retry", nil)
}

func (h *Handler) CancelScheduled(c *gin.Context) {
	accountID := middleware.GetUserID(c)
	messageID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "invalid message ID")
		return
	}

	if err := h.service.CancelScheduled(accountID, uint(messageID)); err != nil {
		handleServiceError(c, err)
		return
	}

	response.SuccessWithMessage(c, "scheduled message cancelled", nil)
}

func (h *Handler) EstimateSMS(c *gin.Context) {
	var req SMSEstimateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	result, err := h.service.EstimateSMS(req)
	if err != nil {
		handleServiceError(c, err)
		return
	}

	response.Success(c, result)
}

func (h *Handler) GetStats(c *gin.Context) {
	accountID := middleware.GetUserID(c)

	stats, err := h.service.GetStats(accountID)
	if err != nil {
		response.InternalError(c, "failed to fetch stats")
		return
	}

	response.Success(c, stats)
}

func (h *Handler) GetDailyStats(c *gin.Context) {
	accountID := middleware.GetUserID(c)
	date := c.Query("date")
	if date == "" {
		response.BadRequest(c, "date parameter is required")
		return
	}

	stats, cost, err := h.service.GetDailyStats(accountID, date)
	if err != nil {
		handleServiceError(c, err)
		return
	}

	response.Success(c, gin.H{"stats": stats, "total_cost": cost})
}

func (h *Handler) GetMonthlyStats(c *gin.Context) {
	accountID := middleware.GetUserID(c)
	year, err := strconv.Atoi(c.Query("year"))
	if err != nil {
		response.BadRequest(c, "invalid year")
		return
	}
	month, err := strconv.Atoi(c.Query("month"))
	if err != nil {
		response.BadRequest(c, "invalid month")
		return
	}

	stats, err := h.service.GetMonthlyStats(accountID, year, month)
	if err != nil {
		handleServiceError(c, err)
		return
	}

	response.Success(c, stats)
}

func (h *Handler) ListBatches(c *gin.Context) {
	accountID := middleware.GetUserID(c)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	perPage, _ := strconv.Atoi(c.DefaultQuery("per_page", "20"))

	batches, total, err := h.service.GetBatches(accountID, page, perPage)
	if err != nil {
		response.InternalError(c, "failed to fetch batches")
		return
	}

	response.Paginated(c, batches, total, page, perPage)
}

func handleServiceError(c *gin.Context, err error) {
	switch err.Error() {
	case "record not found":
		response.NotFound(c, "record not found")
	case "invalid sender ID":
		response.BadRequest(c, "invalid or unauthorized sender ID")
	case "insufficient balance":
		response.BadRequest(c, "insufficient wallet balance")
	case "route not found":
		response.BadRequest(c, "no route found for this phone number")
	case "batch has no recipients":
		response.BadRequest(c, "batch must have at least one recipient")
	case "message cannot be cancelled":
		response.BadRequest(c, "message cannot be cancelled in its current state")
	case "message not found or cannot be cancelled":
		response.NotFound(c, "message not found or cannot be cancelled")
	default:
		if err != nil {
			response.InternalError(c, err.Error())
		} else {
			response.InternalError(c, "internal server error")
		}
	}
}

func (h *Handler) GetDeliveryReports(c *gin.Context) {
	accountID := middleware.GetUserID(c)
	messageID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "invalid message ID")
		return
	}

	result, err := h.service.GetDeliveryReports(accountID, uint(messageID))
	if err != nil {
		handleServiceError(c, err)
		return
	}

	response.Success(c, result)
}
