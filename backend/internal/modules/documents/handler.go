package documents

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

func (h *Handler) CreateDocument(c *fiber.Ctx) error {
	var req CreateDocumentRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, err.Error())
	}

	userID := middleware.GetUserID(c)
	accountID := middleware.GetAccountID(c)

	doc, err := h.service.CreateDocument(userID, accountID, req)
	if err != nil {
		return response.InternalError(c, err.Error())
	}

	return response.Created(c, ToDocumentResponse(doc))
}

func (h *Handler) ListMyDocuments(c *fiber.Ctx) error {
	accountID := middleware.GetAccountID(c)
	page, _ := strconv.Atoi(c.Query("page", "1"))
	perPage, _ := strconv.Atoi(c.Query("per_page", "20"))
	status := c.Query("status")

	docs, total, err := h.service.ListMyDocuments(accountID, page, perPage, status)
	if err != nil {
		return response.InternalError(c, "failed to fetch documents")
	}

	var items []DocumentResponse
	for i := range docs {
		items = append(items, ToDocumentResponse(&docs[i]))
	}

	return response.Paginated(c, items, total, page, perPage)
}

func (h *Handler) ListAllDocuments(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	perPage, _ := strconv.Atoi(c.Query("per_page", "20"))
	status := c.Query("status")

	docs, total, err := h.service.ListAllDocuments(page, perPage, status)
	if err != nil {
		return response.InternalError(c, "failed to fetch documents")
	}

	var items []DocumentResponse
	for i := range docs {
		items = append(items, ToDocumentResponse(&docs[i]))
	}

	return response.Paginated(c, items, total, page, perPage)
}

func (h *Handler) GetDocument(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return response.BadRequest(c, "invalid document ID")
	}

	doc, err := h.service.GetDocument(uint(id))
	if err != nil {
		return response.NotFound(c, "document not found")
	}

	role := middleware.GetUserRole(c)
	if role != "ADMIN" && doc.AccountID != middleware.GetAccountID(c) {
		return response.NotFound(c, "document not found")
	}

	return response.Success(c, ToDocumentResponse(doc))
}

func (h *Handler) ApproveDocument(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return response.BadRequest(c, "invalid document ID")
	}

	var req ReviewDocumentRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, err.Error())
	}

	userID := middleware.GetUserID(c)
	if err := h.service.ApproveDocument(uint(id), userID, req.Note); err != nil {
		return response.NotFound(c, "document not found")
	}

	return response.OK(c, "document approved", nil)
}

func (h *Handler) RejectDocument(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return response.BadRequest(c, "invalid document ID")
	}

	var req ReviewDocumentRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, err.Error())
	}

	userID := middleware.GetUserID(c)
	if err := h.service.RejectDocument(uint(id), userID, req.Note); err != nil {
		return response.NotFound(c, "document not found")
	}

	return response.OK(c, "document rejected", nil)
}

func (h *Handler) DeleteDocument(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return response.BadRequest(c, "invalid document ID")
	}

	accountID := middleware.GetAccountID(c)
	if err := h.service.DeleteDocument(uint(id), accountID); err != nil {
		return response.NotFound(c, "document not found or cannot be deleted")
	}

	return response.OK(c, "document deleted", nil)
}

func (h *Handler) GetPendingCount(c *fiber.Ctx) error {
	count, err := h.service.GetPendingCount()
	if err != nil {
		return response.InternalError(c, "failed to get pending count")
	}

	return response.Success(c, fiber.Map{"pending_count": count})
}
