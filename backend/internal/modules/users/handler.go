package users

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

func (h *Handler) ListUsers(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	search := c.Query("search")
	accountID, _ := strconv.ParseUint(c.DefaultQuery("account_id", "0"), 10, 32)

	users, total, err := h.service.ListUsers(page, limit, search, uint(accountID))
	if err != nil {
		response.InternalServerError(c, "Failed to list users")
		return
	}

	var items []UserResponse
	for i := range users {
		items = append(items, toUserResponse(&users[i]))
	}

	response.Paginated(c, items, total, page, limit)
}

func (h *Handler) CreateUser(c *gin.Context) {
	var req CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	callerAccount := getCallerAccount(c)

	user, err := h.service.CreateUser(req, callerAccount)
	if err != nil {
		handleServiceError(c, err)
		return
	}

	response.CreatedWithMessage(c, "User created successfully", toUserResponse(user))
}

func (h *Handler) GetUser(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid user ID")
		return
	}

	user, err := h.service.GetUser(uint(id))
	if err != nil {
		handleServiceError(c, err)
		return
	}

	response.OK(c, "", toUserResponse(user))
}

func (h *Handler) UpdateUser(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid user ID")
		return
	}

	var req UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	callerAccount := getCallerAccount(c)

	user, err := h.service.UpdateUser(uint(id), req, callerAccount)
	if err != nil {
		handleServiceError(c, err)
		return
	}

	response.OK(c, "User updated successfully", toUserResponse(user))
}

func (h *Handler) DeleteUser(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid user ID")
		return
	}

	callerAccount := getCallerAccount(c)

	if err := h.service.DeleteUser(uint(id), callerAccount); err != nil {
		handleServiceError(c, err)
		return
	}

	response.OK(c, "User deleted successfully", nil)
}

func (h *Handler) AssignRole(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid user ID")
		return
	}

	var req AssignRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	callerAccount := getCallerAccount(c)

	user, err := h.service.AssignRole(uint(id), req, callerAccount)
	if err != nil {
		handleServiceError(c, err)
		return
	}

	response.OK(c, "Role assigned successfully", toUserResponse(user))
}

func toUserResponse(user *models.User) UserResponse {
	return UserResponse{
		ID:        user.ID,
		AccountID: user.AccountID,
		Email:     user.Email,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		Phone:     user.Phone,
		Role:      user.Role,
		IsActive:  user.IsActive,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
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
		response.BadRequest(c, "User with this email already exists")
	case apperrors.ErrInvalidHierarchy:
		response.Forbidden(c, "Invalid role assignment for your account type")
	case apperrors.ErrForbidden:
		response.Forbidden(c, "You don't have permission for this action")
	case apperrors.ErrUnauthorized:
		response.Unauthorized(c, "Unauthorized access")
	case apperrors.ErrCannotDeleteSelf:
		response.BadRequest(c, "Cannot delete your own account")
	case apperrors.ErrCannotChangeOwnRole:
		response.BadRequest(c, "Cannot change your own role")
	default:
		response.InternalServerError(c, "An internal error occurred")
	}
}
