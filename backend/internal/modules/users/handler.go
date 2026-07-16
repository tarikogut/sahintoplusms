package users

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

func (h *Handler) ListUsers(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "20"))
	search := c.Query("search")
	accountID, _ := strconv.ParseUint(c.Query("account_id", "0"), 10, 32)

	users, total, err := h.service.ListUsers(page, limit, search, uint(accountID))
	if err != nil {
		return response.InternalServerError(c, "Failed to list users")
	}

	var items []UserResponse
	for i := range users {
		items = append(items, toUserResponse(&users[i]))
	}

	return response.Paginated(c, items, total, page, limit)
}

func (h *Handler) CreateUser(c *fiber.Ctx) error {
	var req CreateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, err.Error())
	}

	callerAccount := getCallerAccount(c)

	user, err := h.service.CreateUser(req, callerAccount)
	if err != nil {
		return handleServiceError(c, err)
	}

	return response.CreatedWithMessage(c, "User created successfully", toUserResponse(user))
}

func (h *Handler) GetUser(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return response.BadRequest(c, "Invalid user ID")
	}

	user, err := h.service.GetUser(uint(id))
	if err != nil {
		return handleServiceError(c, err)
	}

	return response.OK(c, "", toUserResponse(user))
}

func (h *Handler) UpdateUser(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return response.BadRequest(c, "Invalid user ID")
	}

	var req UpdateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, err.Error())
	}

	callerAccount := getCallerAccount(c)

	user, err := h.service.UpdateUser(uint(id), req, callerAccount)
	if err != nil {
		return handleServiceError(c, err)
	}

	return response.OK(c, "User updated successfully", toUserResponse(user))
}

func (h *Handler) DeleteUser(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return response.BadRequest(c, "Invalid user ID")
	}

	callerAccount := getCallerAccount(c)

	if err := h.service.DeleteUser(uint(id), callerAccount); err != nil {
		return handleServiceError(c, err)
	}

	return response.OK(c, "User deleted successfully", nil)
}

func (h *Handler) AssignRole(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return response.BadRequest(c, "Invalid user ID")
	}

	var req AssignRoleRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, err.Error())
	}

	callerAccount := getCallerAccount(c)

	user, err := h.service.AssignRole(uint(id), req, callerAccount)
	if err != nil {
		return handleServiceError(c, err)
	}

	return response.OK(c, "Role assigned successfully", toUserResponse(user))
}

func toUserResponse(user *models.User) UserResponse {
	return UserResponse{
		ID:        user.ID,
		AccountID: user.AccountID,
		Email:     user.Email,
		Username:  user.Username,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		Phone:     user.Phone,
		Role:      user.Role,
		IsActive:  user.IsActive,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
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
		return response.BadRequest(c, "User with this email already exists")
	case apperrors.ErrInvalidHierarchy:
		return response.Forbidden(c, "Invalid role assignment for your account type")
	case apperrors.ErrForbidden:
		return response.Forbidden(c, "You don't have permission for this action")
	case apperrors.ErrUnauthorized:
		return response.Unauthorized(c, "Unauthorized access")
	case apperrors.ErrCannotDeleteSelf:
		return response.BadRequest(c, "Cannot delete your own account")
	case apperrors.ErrCannotChangeOwnRole:
		return response.BadRequest(c, "Cannot change your own role")
	default:
		return response.InternalServerError(c, "An internal error occurred")
	}
}
