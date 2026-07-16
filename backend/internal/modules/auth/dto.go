package auth

import (
	"time"

	"github.com/sahintoplusms/backend/internal/models"
)

type LoginRequest struct {
	Identifier string `json:"identifier" binding:"required"`
	Password   string `json:"password" binding:"required,min=6"`
	RememberMe bool   `json:"remember_me"`
}

type LoginResponse struct {
	AccessToken  string       `json:"access_token"`
	RefreshToken string       `json:"refresh_token"`
	ExpiresIn    int64        `json:"expires_in"`
	User         UserResponse `json:"user"`
}

type UserResponse struct {
	ID               uint   `json:"id"`
	Username         string `json:"username"`
	Email            string `json:"email"`
	FirstName        string `json:"first_name"`
	LastName         string `json:"last_name"`
	Role             string `json:"role"`
	AccountID        uint   `json:"account_id"`
	AccountType      string `json:"account_type"`
	TwoFactorEnabled bool   `json:"two_factor_enabled"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

type ForgotPasswordRequest struct {
	Email string `json:"email" binding:"required,email"`
}

type ResetPasswordRequest struct {
	Token    string `json:"token" binding:"required"`
	Password string `json:"password" binding:"required,min=6"`
}

type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=6"`
}

type Enable2FAResponse struct {
	Secret    string `json:"secret"`
	QRCodeURL string `json:"qr_code_url"`
}

type Verify2FARequest struct {
	Code string `json:"code" binding:"required"`
}

type ActAsRequest struct {
	UserID uint `json:"user_id" binding:"required"`
}

func ToUserResponse(user *models.User) UserResponse {
	accountType := ""
	if user.Account.ID > 0 {
		accountType = string(user.Account.AccountType)
	}
	return UserResponse{
		ID:               user.ID,
		Username:         user.Username,
		Email:            user.Email,
		FirstName:        user.FirstName,
		LastName:         user.LastName,
		Role:             user.Role,
		AccountID:        user.AccountID,
		AccountType:      accountType,
		TwoFactorEnabled: user.TwoFactorEnabled,
	}
}

type tokenBlacklistEntry struct {
	UserID    uint
	TokenID   string
	ExpiresAt time.Time
}
