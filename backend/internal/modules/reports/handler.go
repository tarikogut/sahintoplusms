package reports

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/sahintoplusms/backend/internal/middleware"
	"github.com/sahintoplusms/backend/internal/models"
	"github.com/sahintoplusms/backend/internal/pkg/response"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) GetSMSReport(c *fiber.Ctx) error {
	role := middleware.GetUserRole(c)
	if role != string(models.RoleAdmin) && role != string(models.RoleAnaBayi) {
		return response.Forbidden(c, "admin or anabAYI access required")
	}

	var req SMSReportRequest
	req.StartDate = c.Query("start_date")
	req.EndDate = c.Query("end_date")
	accountID, _ := strconv.ParseUint(c.Query("account_id"), 10, 32)

	result, err := h.service.GetSMSReport(uint(accountID), req)
	if err != nil {
		return response.InternalError(c, "failed to generate report")
	}

	return response.Success(c, result)
}

func (h *Handler) GetMySMSReport(c *fiber.Ctx) error {
	accountID := middleware.GetUserID(c)
	req := SMSReportRequest{
		StartDate: c.Query("start_date"),
		EndDate:   c.Query("end_date"),
	}

	if req.StartDate == "" || req.EndDate == "" {
		return response.BadRequest(c, "start_date and end_date are required")
	}

	result, err := h.service.GetSMSReport(accountID, req)
	if err != nil {
		return response.InternalError(c, "failed to generate report")
	}

	return response.Success(c, result)
}

func (h *Handler) GetDeliveryReports(c *fiber.Ctx) error {
	role := middleware.GetUserRole(c)
	if role != string(models.RoleAdmin) && role != string(models.RoleAnaBayi) {
		return response.Forbidden(c, "admin or anabAYI access required")
	}

	var req DeliveryReportRequest
	req.StartDate = c.Query("start_date")
	req.EndDate = c.Query("end_date")
	req.Status = c.Query("status")
	req.Page, _ = strconv.Atoi(c.Query("page", "1"))
	req.PerPage, _ = strconv.Atoi(c.Query("per_page", "20"))

	result, total, err := h.service.GetDeliveryReports(0, req)
	if err != nil {
		return response.InternalError(c, "failed to fetch delivery reports")
	}

	return response.Paginated(c, result, total, req.Page, req.PerPage)
}

func (h *Handler) GetBalanceReports(c *fiber.Ctx) error {
	role := middleware.GetUserRole(c)
	if role != string(models.RoleAdmin) && role != string(models.RoleAnaBayi) {
		return response.Forbidden(c, "admin or anabAYI access required")
	}

	result, err := h.service.GetBalanceReports()
	if err != nil {
		return response.InternalError(c, "failed to fetch balance reports")
	}

	return response.Success(c, result)
}

func (h *Handler) GetTransferReports(c *fiber.Ctx) error {
	role := middleware.GetUserRole(c)
	if role != string(models.RoleAdmin) && role != string(models.RoleAnaBayi) {
		return response.Forbidden(c, "admin or anabAYI access required")
	}

	var req TransferReportRequest
	req.StartDate = c.Query("start_date")
	req.EndDate = c.Query("end_date")
	req.Page, _ = strconv.Atoi(c.Query("page", "1"))
	req.PerPage, _ = strconv.Atoi(c.Query("per_page", "20"))

	page := req.Page
	perPage := req.PerPage

	result, total, err := h.service.GetTransferReports(req)
	if err != nil {
		return response.InternalError(c, "failed to fetch transfer reports")
	}

	return response.Paginated(c, result, total, page, perPage)
}

func (h *Handler) GetOverviewReport(c *fiber.Ctx) error {
	role := middleware.GetUserRole(c)
	if role != string(models.RoleAdmin) {
		return response.Forbidden(c, "admin access required")
	}

	result, err := h.service.GetOverviewReport()
	if err != nil {
		return response.InternalError(c, "failed to generate overview report")
	}

	return response.Success(c, result)
}
