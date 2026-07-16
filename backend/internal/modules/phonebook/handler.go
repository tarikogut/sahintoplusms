package phonebook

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

func (h *Handler) CreateContact(c *fiber.Ctx) error {
	var req CreateContactRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, err.Error())
	}

	accountID := middleware.GetUserID(c)
	result, err := h.service.CreateContact(accountID, req)
	if err != nil {
		return handleError(c, err)
	}

	return response.Created(c, result)
}

func (h *Handler) GetContact(c *fiber.Ctx) error {
	accountID := middleware.GetUserID(c)
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return response.BadRequest(c, "invalid contact ID")
	}

	result, err := h.service.GetContact(accountID, uint(id))
	if err != nil {
		return handleError(c, err)
	}

	return response.Success(c, result)
}

func (h *Handler) UpdateContact(c *fiber.Ctx) error {
	accountID := middleware.GetUserID(c)
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return response.BadRequest(c, "invalid contact ID")
	}

	var req UpdateContactRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, err.Error())
	}

	result, err := h.service.UpdateContact(accountID, uint(id), req)
	if err != nil {
		return handleError(c, err)
	}

	return response.Success(c, result)
}

func (h *Handler) DeleteContact(c *fiber.Ctx) error {
	accountID := middleware.GetUserID(c)
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return response.BadRequest(c, "invalid contact ID")
	}

	if err := h.service.DeleteContact(accountID, uint(id)); err != nil {
		return handleError(c, err)
	}

	return response.SuccessWithMessage(c, "contact deleted successfully", nil)
}

func (h *Handler) ListContacts(c *fiber.Ctx) error {
	accountID := middleware.GetUserID(c)

	filter := ContactListFilter{
		Search: c.Query("search"),
	}

	if gid, err := strconv.ParseUint(c.Query("group_id"), 10, 32); err == nil {
		filter.GroupID = uint(gid)
	}

	if c.Query("is_active") != "" {
		isActive := c.Query("is_active") == "true"
		filter.IsActive = &isActive
	}

	if page, err := strconv.Atoi(c.Query("page", "1")); err == nil {
		filter.Page = page
	}
	if perPage, err := strconv.Atoi(c.Query("per_page", "20")); err == nil {
		filter.PerPage = perPage
	}

	contacts, total, err := h.service.ListContacts(accountID, filter)
	if err != nil {
		return response.InternalError(c, "failed to fetch contacts")
	}

	perPage := filter.PerPage
	if perPage < 1 {
		perPage = 20
	}
	return response.Paginated(c, contacts, total, filter.Page, perPage)
}

func (h *Handler) ImportContacts(c *fiber.Ctx) error {
	file, err := c.FormFile("file")
	if err != nil {
		return response.BadRequest(c, "file is required")
	}

	f, err := file.Open()
	if err != nil {
		return response.BadRequest(c, "failed to open uploaded file")
	}
	defer f.Close()

	accountID := middleware.GetUserID(c)
	count, err := h.service.ImportContacts(accountID, f, nil)
	if err != nil {
		return handleError(c, err)
	}

	return response.CreatedWithMessage(c, "contacts imported successfully", fiber.Map{"imported_count": count})
}

func (h *Handler) ExportContacts(c *fiber.Ctx) error {
	accountID := middleware.GetUserID(c)

	csvData, err := h.service.ExportToCSV(accountID)
	if err != nil {
		return response.InternalError(c, "failed to export contacts")
	}

	c.Set("Content-Type", "text/csv")
	c.Set("Content-Disposition", "attachment;filename=contacts.csv")
	return c.SendString(csvData)
}

func (h *Handler) SearchContacts(c *fiber.Ctx) error {
	accountID := middleware.GetUserID(c)
	query := c.Query("q")
	if query == "" {
		return response.BadRequest(c, "search query is required")
	}

	page, _ := strconv.Atoi(c.Query("page", "1"))
	perPage, _ := strconv.Atoi(c.Query("per_page", "20"))

	result, total, err := h.service.SearchContacts(accountID, SearchRequest{
		Query:   query,
		Page:    page,
		PerPage: perPage,
	})
	if err != nil {
		return response.InternalError(c, "search failed")
	}

	return response.Paginated(c, result, total, page, perPage)
}

func (h *Handler) CreateGroup(c *fiber.Ctx) error {
	var req CreateGroupRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, err.Error())
	}

	accountID := middleware.GetUserID(c)
	result, err := h.service.CreateGroup(accountID, req)
	if err != nil {
		return handleError(c, err)
	}

	return response.Created(c, result)
}

func (h *Handler) GetGroup(c *fiber.Ctx) error {
	accountID := middleware.GetUserID(c)
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return response.BadRequest(c, "invalid group ID")
	}

	result, err := h.service.GetGroup(accountID, uint(id))
	if err != nil {
		return handleError(c, err)
	}

	return response.Success(c, result)
}

func (h *Handler) UpdateGroup(c *fiber.Ctx) error {
	accountID := middleware.GetUserID(c)
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return response.BadRequest(c, "invalid group ID")
	}

	var req UpdateGroupRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, err.Error())
	}

	result, err := h.service.UpdateGroup(accountID, uint(id), req)
	if err != nil {
		return handleError(c, err)
	}

	return response.Success(c, result)
}

func (h *Handler) DeleteGroup(c *fiber.Ctx) error {
	accountID := middleware.GetUserID(c)
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return response.BadRequest(c, "invalid group ID")
	}

	if err := h.service.DeleteGroup(accountID, uint(id)); err != nil {
		return handleError(c, err)
	}

	return response.SuccessWithMessage(c, "group deleted successfully", nil)
}

func (h *Handler) ListGroups(c *fiber.Ctx) error {
	accountID := middleware.GetUserID(c)
	page, _ := strconv.Atoi(c.Query("page", "1"))
	perPage, _ := strconv.Atoi(c.Query("per_page", "20"))

	groups, total, err := h.service.ListGroups(accountID, page, perPage)
	if err != nil {
		return response.InternalError(c, "failed to fetch groups")
	}

	return response.Paginated(c, groups, total, page, perPage)
}

func handleError(c *fiber.Ctx, err error) error {
	switch err.Error() {
	case "record not found":
		return response.NotFound(c, "record not found")
	case "duplicate phone number":
		return response.Conflict(c, "a contact with this phone number already exists")
	case "unsupported file format":
		return response.BadRequest(c, "unsupported file format")
	case "batch has no recipients":
		return response.BadRequest(c, "no contacts found in file")
	default:
		return response.InternalError(c, err.Error())
	}
}
