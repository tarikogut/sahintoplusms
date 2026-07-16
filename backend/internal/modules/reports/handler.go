package reports

import (
	"strconv"

	"github.com/gin-gonic/gin"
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

func (h *Handler) GetSMSReport(c *gin.Context) {
	role := middleware.GetUserRole(c)
	if role != string(models.RoleAdmin) && role != string(models.RoleAnaBayi) {
		response.Forbidden(c, "admin or anabAYI access required")
		return
	}

	var req SMSReportRequest
	if err := c.ShouldBind(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	result, err := h.service.GetSMSReport(req.AccountID, req)
	if err != nil {
		response.InternalError(c, "failed to generate report")
		return
	}

	response.Success(c, result)
}

func (h *Handler) GetMySMSReport(c *gin.Context) {
	accountID := middleware.GetUserID(c)
	req := SMSReportRequest{
		StartDate: c.Query("start_date"),
		EndDate:   c.Query("end_date"),
	}

	if req.StartDate == "" || req.EndDate == "" {
		response.BadRequest(c, "start_date and end_date are required")
		return
	}

	result, err := h.service.GetSMSReport(accountID, req)
	if err != nil {
		response.InternalError(c, "failed to generate report")
		return
	}

	response.Success(c, result)
}

func (h *Handler) GetDeliveryReports(c *gin.Context) {
	role := middleware.GetUserRole(c)
	if role != string(models.RoleAdmin) && role != string(models.RoleAnaBayi) {
		response.Forbidden(c, "admin or anabAYI access required")
		return
	}

	var req DeliveryReportRequest
	if err := c.ShouldBind(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	result, total, err := h.service.GetDeliveryReports(0, req)
	if err != nil {
		response.InternalError(c, "failed to fetch delivery reports")
		return
	}

	response.Paginated(c, result, total, req.Page, req.PerPage)
}

func (h *Handler) GetBalanceReports(c *gin.Context) {
	role := middleware.GetUserRole(c)
	if role != string(models.RoleAdmin) && role != string(models.RoleAnaBayi) {
		response.Forbidden(c, "admin or anabAYI access required")
		return
	}

	result, err := h.service.GetBalanceReports()
	if err != nil {
		response.InternalError(c, "failed to fetch balance reports")
		return
	}

	response.Success(c, result)
}

func (h *Handler) GetTransferReports(c *gin.Context) {
	role := middleware.GetUserRole(c)
	if role != string(models.RoleAdmin) && role != string(models.RoleAnaBayi) {
		response.Forbidden(c, "admin or anabAYI access required")
		return
	}

	var req TransferReportRequest
	if err := c.ShouldBind(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	perPage, _ := strconv.Atoi(c.DefaultQuery("per_page", "20"))
	req.Page = page
	req.PerPage = perPage

	result, total, err := h.service.GetTransferReports(req)
	if err != nil {
		response.InternalError(c, "failed to fetch transfer reports")
		return
	}

	response.Paginated(c, result, total, page, perPage)
}

func (h *Handler) GetOverviewReport(c *gin.Context) {
	role := middleware.GetUserRole(c)
	if role != string(models.RoleAdmin) {
		response.Forbidden(c, "admin access required")
		return
	}

	result, err := h.service.GetOverviewReport()
	if err != nil {
		response.InternalError(c, "failed to generate overview report")
		return
	}

	response.Success(c, result)
}
