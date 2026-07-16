package phonebook

import (
	"net/http"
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

func (h *Handler) CreateContact(c *gin.Context) {
	var req CreateContactRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	accountID := middleware.GetUserID(c)
	result, err := h.service.CreateContact(accountID, req)
	if err != nil {
		handleError(c, err)
		return
	}

	response.Created(c, result)
}

func (h *Handler) GetContact(c *gin.Context) {
	accountID := middleware.GetUserID(c)
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "invalid contact ID")
		return
	}

	result, err := h.service.GetContact(accountID, uint(id))
	if err != nil {
		handleError(c, err)
		return
	}

	response.Success(c, result)
}

func (h *Handler) UpdateContact(c *gin.Context) {
	accountID := middleware.GetUserID(c)
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "invalid contact ID")
		return
	}

	var req UpdateContactRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	result, err := h.service.UpdateContact(accountID, uint(id), req)
	if err != nil {
		handleError(c, err)
		return
	}

	response.Success(c, result)
}

func (h *Handler) DeleteContact(c *gin.Context) {
	accountID := middleware.GetUserID(c)
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "invalid contact ID")
		return
	}

	if err := h.service.DeleteContact(accountID, uint(id)); err != nil {
		handleError(c, err)
		return
	}

	response.SuccessWithMessage(c, "contact deleted successfully", nil)
}

func (h *Handler) ListContacts(c *gin.Context) {
	accountID := middleware.GetUserID(c)

	filter := ContactListFilter{
		Search:   c.Query("search"),
	}

	if gid, err := strconv.ParseUint(c.Query("group_id"), 10, 32); err == nil {
		filter.GroupID = uint(gid)
	}

	if c.Query("is_active") != "" {
		isActive := c.Query("is_active") == "true"
		filter.IsActive = &isActive
	}

	if page, err := strconv.Atoi(c.DefaultQuery("page", "1")); err == nil {
		filter.Page = page
	}
	if perPage, err := strconv.Atoi(c.DefaultQuery("per_page", "20")); err == nil {
		filter.PerPage = perPage
	}

	contacts, total, err := h.service.ListContacts(accountID, filter)
	if err != nil {
		response.InternalError(c, "failed to fetch contacts")
		return
	}

	perPage := filter.PerPage
	if perPage < 1 {
		perPage = 20
	}
	response.Paginated(c, contacts, total, filter.Page, perPage)
}

func (h *Handler) ImportContacts(c *gin.Context) {
	file, _, err := c.Request.FormFile("file")
	if err != nil {
		response.BadRequest(c, "file is required")
		return
	}
	defer file.Close()

	accountID := middleware.GetUserID(c)
	count, err := h.service.ImportContacts(accountID, file, nil)
	if err != nil {
		handleError(c, err)
		return
	}

	response.CreatedWithMessage(c, "contacts imported successfully", gin.H{"imported_count": count})
}

func (h *Handler) ExportContacts(c *gin.Context) {
	accountID := middleware.GetUserID(c)

	csvData, err := h.service.ExportToCSV(accountID)
	if err != nil {
		response.InternalError(c, "failed to export contacts")
		return
	}

	c.Header("Content-Type", "text/csv")
	c.Header("Content-Disposition", "attachment;filename=contacts.csv")
	c.String(http.StatusOK, csvData)
}

func (h *Handler) SearchContacts(c *gin.Context) {
	accountID := middleware.GetUserID(c)
	query := c.Query("q")
	if query == "" {
		response.BadRequest(c, "search query is required")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	perPage, _ := strconv.Atoi(c.DefaultQuery("per_page", "20"))

	result, total, err := h.service.SearchContacts(accountID, SearchRequest{
		Query:   query,
		Page:    page,
		PerPage: perPage,
	})
	if err != nil {
		response.InternalError(c, "search failed")
		return
	}

	response.Paginated(c, result, total, page, perPage)
}

func (h *Handler) CreateGroup(c *gin.Context) {
	var req CreateGroupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	accountID := middleware.GetUserID(c)
	result, err := h.service.CreateGroup(accountID, req)
	if err != nil {
		handleError(c, err)
		return
	}

	response.Created(c, result)
}

func (h *Handler) GetGroup(c *gin.Context) {
	accountID := middleware.GetUserID(c)
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "invalid group ID")
		return
	}

	result, err := h.service.GetGroup(accountID, uint(id))
	if err != nil {
		handleError(c, err)
		return
	}

	response.Success(c, result)
}

func (h *Handler) UpdateGroup(c *gin.Context) {
	accountID := middleware.GetUserID(c)
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "invalid group ID")
		return
	}

	var req UpdateGroupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	result, err := h.service.UpdateGroup(accountID, uint(id), req)
	if err != nil {
		handleError(c, err)
		return
	}

	response.Success(c, result)
}

func (h *Handler) DeleteGroup(c *gin.Context) {
	accountID := middleware.GetUserID(c)
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "invalid group ID")
		return
	}

	if err := h.service.DeleteGroup(accountID, uint(id)); err != nil {
		handleError(c, err)
		return
	}

	response.SuccessWithMessage(c, "group deleted successfully", nil)
}

func (h *Handler) ListGroups(c *gin.Context) {
	accountID := middleware.GetUserID(c)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	perPage, _ := strconv.Atoi(c.DefaultQuery("per_page", "20"))

	groups, total, err := h.service.ListGroups(accountID, page, perPage)
	if err != nil {
		response.InternalError(c, "failed to fetch groups")
		return
	}

	response.Paginated(c, groups, total, page, perPage)
}

func handleError(c *gin.Context, err error) {
	switch err.Error() {
	case "record not found":
		response.NotFound(c, "record not found")
	case "duplicate phone number":
		response.Conflict(c, "a contact with this phone number already exists")
	case "unsupported file format":
		response.BadRequest(c, "unsupported file format")
	case "batch has no recipients":
		response.BadRequest(c, "no contacts found in file")
	default:
		response.InternalError(c, err.Error())
	}
}
