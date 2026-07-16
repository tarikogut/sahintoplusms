package accounts

import (
	"strconv"

	"github.com/gin-gonic/gin"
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

func (h *Handler) ListAccounts(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	search := c.Query("search")
	accountType := c.Query("account_type")

	callerAccount := getCallerAccount(c)

	accounts, total, err := h.service.ListAccounts(page, limit, search, accountType, callerAccount)
	if err != nil {
		response.InternalServerError(c, "Failed to list accounts")
		return
	}

	var items []AccountResponse
	for i := range accounts {
		childrenCount, _ := h.service.repo.CountChildren(accounts[i].ID)
		items = append(items, ToAccountResponse(&accounts[i], childrenCount))
	}

	response.Paginated(c, items, total, page, limit)
}

func (h *Handler) CreateAccount(c *gin.Context) {
	var req CreateAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	callerAccount := getCallerAccount(c)

	account, err := h.service.CreateAccount(req, callerAccount)
	if err != nil {
		handleServiceError(c, err)
		return
	}

	childrenCount, _ := h.service.repo.CountChildren(account.ID)
	response.CreatedWithMessage(c, "Account created successfully", ToAccountResponse(account, childrenCount))
}

func (h *Handler) GetAccount(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid account ID")
		return
	}

	callerAccount := getCallerAccount(c)

	account, err := h.service.GetAccount(uint(id), callerAccount)
	if err != nil {
		handleServiceError(c, err)
		return
	}

	childrenCount, _ := h.service.repo.CountChildren(account.ID)
	response.OK(c, "", ToAccountResponse(account, childrenCount))
}

func (h *Handler) UpdateAccount(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid account ID")
		return
	}

	var req UpdateAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	callerAccount := getCallerAccount(c)

	account, err := h.service.UpdateAccount(uint(id), req, callerAccount)
	if err != nil {
		handleServiceError(c, err)
		return
	}

	childrenCount, _ := h.service.repo.CountChildren(account.ID)
	response.OK(c, "Account updated successfully", ToAccountResponse(account, childrenCount))
}

func (h *Handler) DeleteAccount(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid account ID")
		return
	}

	callerAccount := getCallerAccount(c)

	if err := h.service.DeleteAccount(uint(id), callerAccount); err != nil {
		handleServiceError(c, err)
		return
	}

	response.OK(c, "Account deleted successfully", nil)
}

func (h *Handler) GetAccountTree(c *gin.Context) {
	idStr := c.DefaultQuery("root_id", "1")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid root_id")
		return
	}

	tree, err := h.service.GetAccountTree(uint(id))
	if err != nil {
		handleServiceError(c, err)
		return
	}

	response.OK(c, "", tree)
}

func (h *Handler) GetAccountUsers(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid account ID")
		return
	}

	users, err := h.service.GetAccountUsers(uint(id))
	if err != nil {
		handleServiceError(c, err)
		return
	}

	response.OK(c, "", users)
}

func getCallerAccount(c *gin.Context) *models.Account {
	accountObj, exists := c.Get("account")
	if !exists {
		return nil
	}
	account, ok := accountObj.(*models.Account)
	if !ok {
		return nil
	}
	return account
}

func handleServiceError(c *gin.Context, err error) {
	switch err {
	case apperrors.ErrNotFound:
		response.NotFound(c, "Resource not found")
	case apperrors.ErrAlreadyExists:
		response.BadRequest(c, "Resource already exists")
	case apperrors.ErrInvalidHierarchy:
		response.Forbidden(c, "Invalid account hierarchy")
	case apperrors.ErrForbidden:
		response.Forbidden(c, "You don't have permission for this action")
	case apperrors.ErrUnauthorized:
		response.Unauthorized(c, "Unauthorized access")
	case apperrors.ErrHasChildren:
		response.BadRequest(c, "Cannot delete account with children")
	default:
		response.InternalServerError(c, "An internal error occurred")
	}
}
