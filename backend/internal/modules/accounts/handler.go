package accounts

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/sahintoplusms/backend/internal/models"
	apperrors "github.com/sahintoplusms/backend/internal/pkg/errors"
	"github.com/sahintoplusms/backend/internal/pkg/response"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) ListAccounts(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "20"))
	search := c.Query("search")
	accountType := c.Query("account_type")

	callerAccount := getCallerAccount(c)

	accounts, total, err := h.service.ListAccounts(page, limit, search, accountType, callerAccount)
	if err != nil {
		return response.InternalServerError(c, "Failed to list accounts")
	}

	var items []AccountResponse
	for i := range accounts {
		childrenCount, _ := h.service.repo.CountChildren(accounts[i].ID)
		items = append(items, ToAccountResponse(&accounts[i], childrenCount))
	}

	return response.Paginated(c, items, total, page, limit)
}

func (h *Handler) CreateAccount(c *fiber.Ctx) error {
	var req CreateAccountRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, err.Error())
	}

	callerAccount := getCallerAccount(c)

	account, err := h.service.CreateAccount(req, callerAccount)
	if err != nil {
		return handleServiceError(c, err)
	}

	childrenCount, _ := h.service.repo.CountChildren(account.ID)
	return response.CreatedWithMessage(c, "Account created successfully", ToAccountResponse(account, childrenCount))
}

func (h *Handler) GetAccount(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return response.BadRequest(c, "Invalid account ID")
	}

	callerAccount := getCallerAccount(c)

	account, err := h.service.GetAccount(uint(id), callerAccount)
	if err != nil {
		return handleServiceError(c, err)
	}

	childrenCount, _ := h.service.repo.CountChildren(account.ID)
	return response.OK(c, "", ToAccountResponse(account, childrenCount))
}

func (h *Handler) UpdateAccount(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return response.BadRequest(c, "Invalid account ID")
	}

	var req UpdateAccountRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, err.Error())
	}

	callerAccount := getCallerAccount(c)

	account, err := h.service.UpdateAccount(uint(id), req, callerAccount)
	if err != nil {
		return handleServiceError(c, err)
	}

	childrenCount, _ := h.service.repo.CountChildren(account.ID)
	return response.OK(c, "Account updated successfully", ToAccountResponse(account, childrenCount))
}

func (h *Handler) DeleteAccount(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return response.BadRequest(c, "Invalid account ID")
	}

	callerAccount := getCallerAccount(c)

	if err := h.service.DeleteAccount(uint(id), callerAccount); err != nil {
		return handleServiceError(c, err)
	}

	return response.OK(c, "Account deleted successfully", nil)
}

func (h *Handler) GetAccountTree(c *fiber.Ctx) error {
	idStr := c.Query("root_id", "1")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return response.BadRequest(c, "Invalid root_id")
	}

	tree, err := h.service.GetAccountTree(uint(id))
	if err != nil {
		return handleServiceError(c, err)
	}

	return response.OK(c, "", tree)
}

func (h *Handler) GetAccountUsers(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return response.BadRequest(c, "Invalid account ID")
	}

	users, err := h.service.GetAccountUsers(uint(id))
	if err != nil {
		return handleServiceError(c, err)
	}

	return response.OK(c, "", users)
}

func getCallerAccount(c *fiber.Ctx) *models.Account {
	accountObj := c.Locals("account")
	if accountObj == nil {
		return nil
	}
	account, ok := accountObj.(*models.Account)
	if !ok {
		return nil
	}
	return account
}

func handleServiceError(c *fiber.Ctx, err error) error {
	switch err {
	case apperrors.ErrNotFound:
		return response.NotFound(c, "Resource not found")
	case apperrors.ErrAlreadyExists:
		return response.BadRequest(c, "Resource already exists")
	case apperrors.ErrInvalidHierarchy:
		return response.Forbidden(c, "Invalid account hierarchy")
	case apperrors.ErrForbidden:
		return response.Forbidden(c, "You don't have permission for this action")
	case apperrors.ErrUnauthorized:
		return response.Unauthorized(c, "Unauthorized access")
	case apperrors.ErrHasChildren:
		return response.BadRequest(c, "Cannot delete account with children")
	default:
		return response.InternalServerError(c, "An internal error occurred")
	}
}
