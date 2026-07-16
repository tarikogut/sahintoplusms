package wallet

import (
	"errors"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/sahintoplusms/backend/internal/models"
	apperrors "github.com/sahintoplusms/backend/internal/pkg/errors"
	"github.com/sahintoplusms/backend/internal/pkg/response"
	"gorm.io/gorm"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) GetBalance(c *fiber.Ctx) error {
	accountID := getAccountIDFromContext(c)
	if accountID == 0 {
		return response.Unauthorized(c, "Account not found in context")
	}

	wallet, err := h.service.GetBalance(accountID)
	if err != nil {
		return response.InternalServerError(c, "Failed to get wallet balance")
	}

	return response.OK(c, "", ToWalletResponse(wallet))
}

func (h *Handler) TransferCredits(c *fiber.Ctx) error {
	accountID := getAccountIDFromContext(c)
	if accountID == 0 {
		return response.Unauthorized(c, "Account not found in context")
	}

	var req TransferRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, err.Error())
	}

	callerAccount := getCallerAccount(c)

	tx, err := h.service.TransferCredits(accountID, req, callerAccount)
	if err != nil {
		return handleServiceError(c, err)
	}

	return response.CreatedWithMessage(c, "Transfer successful", ToTransactionResponse(tx))
}

func (h *Handler) TopUpCredits(c *fiber.Ctx) error {
	callerAccountID := getAccountIDFromContext(c)
	if callerAccountID == 0 {
		return response.Unauthorized(c, "Account not found in context")
	}

	var req TopUpRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, err.Error())
	}

	tx, err := h.service.TopUpCredits(callerAccountID, req)
	if err != nil {
		return handleServiceError(c, err)
	}

	return response.CreatedWithMessage(c, "Top-up successful", ToTransactionResponse(tx))
}

func (h *Handler) ListTransactions(c *fiber.Ctx) error {
	accountID := getAccountIDFromContext(c)
	if accountID == 0 {
		return response.Unauthorized(c, "Account not found in context")
	}

	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "20"))
	creditType := c.Query("credit_type")
	status := c.Query("status")

	transactions, total, err := h.service.GetTransactions(accountID, page, limit, creditType, status)
	if err != nil {
		return response.InternalServerError(c, "Failed to list transactions")
	}

	var items []TransactionResponse
	for i := range transactions {
		items = append(items, ToTransactionResponse(&transactions[i]))
	}

	return response.Paginated(c, items, total, page, limit)
}

func (h *Handler) GetTransaction(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return response.BadRequest(c, "Invalid transaction ID")
	}

	tx, err := h.service.GetTransactionByID(uint(id))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return response.NotFound(c, "Transaction not found")
		}
		return response.InternalServerError(c, "Failed to get transaction")
	}

	accountID := getAccountIDFromContext(c)
	if accountID != 0 && tx.AccountID != accountID {
		return response.Forbidden(c, "You don't have access to this transaction")
	}

	return response.OK(c, "", ToTransactionResponse(tx))
}

func getAccountIDFromContext(c *fiber.Ctx) uint {
	id := c.Locals("account_id")
	if id == nil {
		return 0
	}
	accountID, ok := id.(uint)
	if !ok {
		return 0
	}
	return accountID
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
	case apperrors.ErrInsufficientCredits:
		return response.BadRequest(c, "Insufficient credits")
	case apperrors.ErrInvalidCreditType:
		return response.BadRequest(c, "Invalid credit type, must be sms or red_sms")
	case apperrors.ErrInvalidAmount:
		return response.BadRequest(c, "Amount must be positive")
	case apperrors.ErrSameAccount:
		return response.BadRequest(c, "Cannot transfer to the same account")
	case apperrors.ErrParentOnly:
		return response.Forbidden(c, "Only parent accounts can transfer to child accounts")
	case apperrors.ErrForbidden:
		return response.Forbidden(c, "You don't have permission for this action")
	default:
		return response.InternalServerError(c, "An internal error occurred")
	}
}
