package auth

import (
	"github.com/gofiber/fiber/v2"

	apperrors "github.com/sahintoplusms/backend/internal/pkg/errors"
	"github.com/sahintoplusms/backend/internal/pkg/response"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Login(c *fiber.Ctx) error {
	var req LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, err.Error())
	}

	res, err := h.service.Login(&req)
	if err != nil {
		return handleServiceError(c, err)
	}

	return response.OK(c, "login successful", res)
}

func (h *Handler) RefreshToken(c *fiber.Ctx) error {
	var req RefreshRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, err.Error())
	}

	res, err := h.service.RefreshToken(&req)
	if err != nil {
		return handleServiceError(c, err)
	}

	return response.OK(c, "token refreshed successfully", res)
}

func (h *Handler) Logout(c *fiber.Ctx) error {
	userID := c.Locals("user_id")
	if userID == nil {
		return response.Unauthorized(c, "unauthorized")
	}

	var req RefreshRequest
	_ = c.BodyParser(&req)

	if err := h.service.Logout(userID.(uint), req.RefreshToken); err != nil {
		return handleServiceError(c, err)
	}

	return response.OK(c, "logged out successfully", nil)
}

func (h *Handler) ForgotPassword(c *fiber.Ctx) error {
	var req ForgotPasswordRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, err.Error())
	}

	if err := h.service.ForgotPassword(req.Email); err != nil {
		return handleServiceError(c, err)
	}

	return response.OK(c, "password reset email sent", nil)
}

func (h *Handler) ResetPassword(c *fiber.Ctx) error {
	var req ResetPasswordRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, err.Error())
	}

	if err := h.service.ResetPassword(req.Token, req.Password); err != nil {
		return handleServiceError(c, err)
	}

	return response.OK(c, "password reset successfully", nil)
}

func (h *Handler) ChangePassword(c *fiber.Ctx) error {
	userID := c.Locals("user_id")
	if userID == nil {
		return response.Unauthorized(c, "unauthorized")
	}

	var req ChangePasswordRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, err.Error())
	}

	if err := h.service.ChangePassword(userID.(uint), &req); err != nil {
		return handleServiceError(c, err)
	}

	return response.OK(c, "password changed successfully", nil)
}

func (h *Handler) GetCurrentUser(c *fiber.Ctx) error {
	userID := c.Locals("user_id")
	if userID == nil {
		return response.Unauthorized(c, "unauthorized")
	}

	user, err := h.service.GetCurrentUser(userID.(uint))
	if err != nil {
		return handleServiceError(c, err)
	}

	return response.OK(c, "user retrieved successfully", user)
}

func (h *Handler) Enable2FA(c *fiber.Ctx) error {
	userID := c.Locals("user_id")
	if userID == nil {
		return response.Unauthorized(c, "unauthorized")
	}

	res, err := h.service.Enable2FA(userID.(uint))
	if err != nil {
		return handleServiceError(c, err)
	}

	return response.OK(c, "2FA enabled. Scan QR code and verify", res)
}

func (h *Handler) Verify2FA(c *fiber.Ctx) error {
	userID := c.Locals("user_id")
	if userID == nil {
		return response.Unauthorized(c, "unauthorized")
	}

	var req Verify2FARequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, err.Error())
	}

	if err := h.service.Verify2FA(userID.(uint), req.Code); err != nil {
		return handleServiceError(c, err)
	}

	return response.OK(c, "2FA verified and enabled successfully", nil)
}

func (h *Handler) Disable2FA(c *fiber.Ctx) error {
	userID := c.Locals("user_id")
	if userID == nil {
		return response.Unauthorized(c, "unauthorized")
	}

	var req Verify2FARequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, err.Error())
	}

	if err := h.service.Disable2FA(userID.(uint), req.Code); err != nil {
		return handleServiceError(c, err)
	}

	return response.OK(c, "2FA disabled successfully", nil)
}

func (h *Handler) ActAs(c *fiber.Ctx) error {
	callerUserID := c.Locals("user_id")
	if callerUserID == nil {
		return response.Unauthorized(c, "unauthorized")
	}

	var req ActAsRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, err.Error())
	}

	res, err := h.service.ActAs(callerUserID.(uint), req.UserID)
	if err != nil {
		return handleServiceError(c, err)
	}

	return response.OK(c, "logged in as user successfully", res)
}

func handleServiceError(c *fiber.Ctx, err error) error {
	if appErr, ok := err.(*apperrors.AppError); ok {
		switch appErr.Code {
		case 400:
			return response.BadRequest(c, appErr.Message)
		case 401:
			return response.Unauthorized(c, appErr.Message)
		case 403:
			return response.Forbidden(c, appErr.Message)
		case 404:
			return response.NotFound(c, appErr.Message)
		case 409:
			return response.Conflict(c, appErr.Message)
		case 429:
			return response.TooManyRequests(c, appErr.Message)
		default:
			return response.InternalServerError(c, appErr.Message)
		}
	}
	return response.InternalServerError(c, "an unexpected error occurred")
}
