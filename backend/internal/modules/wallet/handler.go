package wallet

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"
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

func (h *Handler) GetBalance(c *gin.Context) {
	accountID := getAccountIDFromContext(c)
	if accountID == 0 {
		response.Unauthorized(c, "Account not found in context")
		return
	}

	wallet, err := h.service.GetBalance(accountID)
	if err != nil {
		response.InternalServerError(c, "Failed to get wallet balance")
		return
	}

	response.OK(c, "", ToWalletResponse(wallet))
}

func (h *Handler) TransferCredits(c *gin.Context) {
	accountID := getAccountIDFromContext(c)
	if accountID == 0 {
		response.Unauthorized(c, "Account not found in context")
		return
	}

	var req TransferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	callerAccount := getCallerAccount(c)

	tx, err := h.service.TransferCredits(accountID, req, callerAccount)
	if err != nil {
		handleServiceError(c, err)
		return
	}

	response.CreatedWithMessage(c, "Transfer successful", ToTransactionResponse(tx))
}

func (h *Handler) ListTransactions(c *gin.Context) {
	accountID := getAccountIDFromContext(c)
	if accountID == 0 {
		response.Unauthorized(c, "Account not found in context")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	creditType := c.Query("credit_type")
	status := c.Query("status")

	transactions, total, err := h.service.GetTransactions(accountID, page, limit, creditType, status)
	if err != nil {
		response.InternalServerError(c, "Failed to list transactions")
		return
	}

	var items []TransactionResponse
	for i := range transactions {
		items = append(items, ToTransactionResponse(&transactions[i]))
	}

	response.Paginated(c, items, total, page, limit)
}

func (h *Handler) GetTransaction(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid transaction ID")
		return
	}

	tx, err := h.service.GetTransactionByID(uint(id))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.NotFound(c, "Transaction not found")
			return
		}
		response.InternalServerError(c, "Failed to get transaction")
		return
	}

	accountID := getAccountIDFromContext(c)
	if accountID != 0 && tx.AccountID != accountID {
		response.Forbidden(c, "You don't have access to this transaction")
		return
	}

	response.OK(c, "", ToTransactionResponse(tx))
}

func getAccountIDFromContext(c *gin.Context) uint {
	id, exists := c.Get("account_id")
	if !exists {
		return 0
	}
	accountID, ok := id.(uint)
	if !ok {
		return 0
	}
	return accountID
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
	case apperrors.ErrInsufficientCredits:
		response.BadRequest(c, "Insufficient credits")
	case apperrors.ErrInvalidCreditType:
		response.BadRequest(c, "Invalid credit type, must be sms or red_sms")
	case apperrors.ErrInvalidAmount:
		response.BadRequest(c, "Amount must be positive")
	case apperrors.ErrSameAccount:
		response.BadRequest(c, "Cannot transfer to the same account")
	case apperrors.ErrParentOnly:
		response.Forbidden(c, "Only parent accounts can transfer to child accounts")
	case apperrors.ErrForbidden:
		response.Forbidden(c, "You don't have permission for this action")
	default:
		response.InternalServerError(c, "An internal error occurred")
	}
}
