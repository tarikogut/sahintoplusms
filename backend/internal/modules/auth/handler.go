package auth

import (
	"github.com/gin-gonic/gin"

	apperrors "github.com/sahintoplusms/backend/internal/pkg/errors"
	"github.com/sahintoplusms/backend/internal/pkg/response"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	res, err := h.service.Login(&req)
	if err != nil {
		handleServiceError(c, err)
		return
	}

	response.OK(c, "login successful", res)
}

func (h *Handler) RefreshToken(c *gin.Context) {
	var req RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	res, err := h.service.RefreshToken(&req)
	if err != nil {
		handleServiceError(c, err)
		return
	}

	response.OK(c, "token refreshed successfully", res)
}

func (h *Handler) Logout(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		response.Unauthorized(c, "unauthorized")
		return
	}

	var req RefreshRequest
	_ = c.ShouldBindJSON(&req)

	if err := h.service.Logout(userID.(uint), req.RefreshToken); err != nil {
		handleServiceError(c, err)
		return
	}

	response.OK(c, "logged out successfully", nil)
}

func (h *Handler) ForgotPassword(c *gin.Context) {
	var req ForgotPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	if err := h.service.ForgotPassword(req.Email); err != nil {
		handleServiceError(c, err)
		return
	}

	response.OK(c, "password reset email sent", nil)
}

func (h *Handler) ResetPassword(c *gin.Context) {
	var req ResetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	if err := h.service.ResetPassword(req.Token, req.Password); err != nil {
		handleServiceError(c, err)
		return
	}

	response.OK(c, "password reset successfully", nil)
}

func (h *Handler) ChangePassword(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		response.Unauthorized(c, "unauthorized")
		return
	}

	var req ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	if err := h.service.ChangePassword(userID.(uint), &req); err != nil {
		handleServiceError(c, err)
		return
	}

	response.OK(c, "password changed successfully", nil)
}

func (h *Handler) GetCurrentUser(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		response.Unauthorized(c, "unauthorized")
		return
	}

	user, err := h.service.GetCurrentUser(userID.(uint))
	if err != nil {
		handleServiceError(c, err)
		return
	}

	response.OK(c, "user retrieved successfully", user)
}

func (h *Handler) Enable2FA(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		response.Unauthorized(c, "unauthorized")
		return
	}

	res, err := h.service.Enable2FA(userID.(uint))
	if err != nil {
		handleServiceError(c, err)
		return
	}

	response.OK(c, "2FA enabled. Scan QR code and verify", res)
}

func (h *Handler) Verify2FA(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		response.Unauthorized(c, "unauthorized")
		return
	}

	var req Verify2FARequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	if err := h.service.Verify2FA(userID.(uint), req.Code); err != nil {
		handleServiceError(c, err)
		return
	}

	response.OK(c, "2FA verified and enabled successfully", nil)
}

func (h *Handler) Disable2FA(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		response.Unauthorized(c, "unauthorized")
		return
	}

	var req Verify2FARequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	if err := h.service.Disable2FA(userID.(uint), req.Code); err != nil {
		handleServiceError(c, err)
		return
	}

	response.OK(c, "2FA disabled successfully", nil)
}

func handleServiceError(c *gin.Context, err error) {
	if appErr, ok := err.(*apperrors.AppError); ok {
		switch appErr.Code {
		case 400:
			response.BadRequest(c, appErr.Message)
		case 401:
			response.Unauthorized(c, appErr.Message)
		case 403:
			response.Forbidden(c, appErr.Message)
		case 404:
			response.NotFound(c, appErr.Message)
		case 409:
			response.Conflict(c, appErr.Message)
		case 429:
			response.TooManyRequests(c, appErr.Message)
		default:
			response.InternalServerError(c, appErr.Message)
		}
		return
	}
	response.InternalServerError(c, "an unexpected error occurred")
}
