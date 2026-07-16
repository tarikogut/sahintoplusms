package auth

import (
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base32"
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"github.com/sahintoplusms/backend/internal/config"
	"github.com/sahintoplusms/backend/internal/models"
	apperrors "github.com/sahintoplusms/backend/internal/pkg/errors"
)

type Service struct {
	repo   *Repository
	redis  *redis.Client
	config *config.Config
}

func NewService(db *gorm.DB, redisClient *redis.Client, cfg *config.Config) *Service {
	return &Service{
		repo:   NewRepository(db),
		redis:  redisClient,
		config: cfg,
	}
}

type Claims struct {
	UserID      uint   `json:"user_id"`
	AccountID   uint   `json:"account_id"`
	AccountType string `json:"account_type"`
	Role        string `json:"role"`
	Email       string `json:"email"`
	jwt.RegisteredClaims
}

func (s *Service) Login(req *LoginRequest) (*LoginResponse, error) {
	user, err := s.repo.FindUserByIdentifier(req.Identifier)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.Unauthorized("invalid email or password")
		}
		return nil, apperrors.InternalServerError("failed to find user")
	}

	if !user.IsActive {
		return nil, apperrors.Unauthorized("account is inactive")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, apperrors.Unauthorized("invalid email or password")
	}

	now := time.Now()
	user.LastLoginAt = &now
	if err := s.repo.UpdateUser(user); err != nil {
		return nil, apperrors.InternalServerError("failed to update user")
	}

	accessToken, expiresIn, err := s.generateAccessToken(user)
	if err != nil {
		return nil, apperrors.InternalServerError("failed to generate access token")
	}

	refreshExpiryMinutes := s.config.RefreshExpiry
	if req.RememberMe {
		refreshExpiryMinutes = s.config.RefreshExpiryLong
	}

	refreshToken, err := s.generateRefreshToken(user, refreshExpiryMinutes)
	if err != nil {
		return nil, apperrors.InternalServerError("failed to generate refresh token")
	}

	return &LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    expiresIn,
		User:         ToUserResponse(user),
	}, nil
}

func (s *Service) RefreshToken(req *RefreshRequest) (*LoginResponse, error) {
	claims, err := s.validateRefreshToken(req.RefreshToken)
	if err != nil {
		return nil, apperrors.Unauthorized("invalid or expired refresh token")
	}

	ctx := context.Background()
	tokenKey := fmt.Sprintf("refresh_token:%d:%s", claims.UserID, claims.ID)
	exists, err := s.redis.Exists(ctx, tokenKey).Result()
	if err != nil || exists == 0 {
		return nil, apperrors.Unauthorized("refresh token has been revoked")
	}

	user, err := s.repo.FindUserByID(claims.UserID)
	if err != nil {
		return nil, apperrors.Unauthorized("user not found")
	}

	s.redis.Del(ctx, tokenKey)

	accessToken, expiresIn, err := s.generateAccessToken(user)
	if err != nil {
		return nil, apperrors.InternalServerError("failed to generate access token")
	}

	refreshToken, err := s.generateRefreshToken(user, s.config.RefreshExpiry)
	if err != nil {
		return nil, apperrors.InternalServerError("failed to generate refresh token")
	}

	return &LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    expiresIn,
		User:         ToUserResponse(user),
	}, nil
}

func (s *Service) Logout(userID uint, refreshToken string) error {
	ctx := context.Background()

	if refreshToken != "" {
		claims, err := s.validateRefreshToken(refreshToken)
		if err == nil && claims.UserID == userID {
			tokenKey := fmt.Sprintf("refresh_token:%d:%s", userID, claims.ID)
			s.redis.Del(ctx, tokenKey)
		}
	}

	return nil
}

func (s *Service) ForgotPassword(email string) error {
	user, err := s.repo.FindUserByEmailIncludingInactive(email)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil
		}
		return apperrors.InternalServerError("failed to find user")
	}

	resetToken := uuid.New().String()
	ctx := context.Background()
	key := fmt.Sprintf("password_reset:%d", user.ID)
	s.redis.Set(ctx, key, resetToken, time.Hour)

	fmt.Printf("[MOCK EMAIL] Password reset token for %s: %s\n", user.Email, resetToken)
	fmt.Printf("[MOCK EMAIL] Reset URL: %s/reset-password?token=%s\n", s.config.FrontendURL, resetToken)

	return nil
}

func (s *Service) ResetPassword(token string, newPassword string) error {
	ctx := context.Background()

	keys, err := s.redis.Keys(ctx, "password_reset:*").Result()
	if err != nil {
		return apperrors.InternalServerError("failed to verify reset token")
	}

	var userID uint
	var storedToken string

	for _, key := range keys {
		val, err := s.redis.Get(ctx, key).Result()
		if err != nil {
			continue
		}
		if val == token {
			parts := strings.Split(key, ":")
			if len(parts) == 2 {
				id, err := strconv.ParseUint(parts[1], 10, 32)
				if err == nil {
					userID = uint(id)
					storedToken = val
					break
				}
			}
		}
	}

	if userID == 0 || storedToken != token {
		return apperrors.BadRequest("invalid or expired reset token")
	}

	user, err := s.repo.FindUserByID(userID)
	if err != nil {
		return apperrors.BadRequest("user not found")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return apperrors.InternalServerError("failed to hash password")
	}

	user.Password = string(hashedPassword)
	if err := s.repo.UpdateUser(user); err != nil {
		return apperrors.InternalServerError("failed to update password")
	}

	s.redis.Del(ctx, fmt.Sprintf("password_reset:%d", userID))

	return nil
}

func (s *Service) ChangePassword(userID uint, req *ChangePasswordRequest) error {
	user, err := s.repo.FindUserByID(userID)
	if err != nil {
		return apperrors.NotFound("user not found")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.OldPassword)); err != nil {
		return apperrors.BadRequest("current password is incorrect")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return apperrors.InternalServerError("failed to hash password")
	}

	user.Password = string(hashedPassword)
	if err := s.repo.UpdateUser(user); err != nil {
		return apperrors.InternalServerError("failed to update password")
	}

	return nil
}

func (s *Service) GetCurrentUser(userID uint) (*UserResponse, error) {
	user, err := s.repo.FindUserByID(userID)
	if err != nil {
		return nil, apperrors.NotFound("user not found")
	}

	resp := ToUserResponse(user)
	return &resp, nil
}

func (s *Service) Enable2FA(userID uint) (*Enable2FAResponse, error) {
	user, err := s.repo.FindUserByID(userID)
	if err != nil {
		return nil, apperrors.NotFound("user not found")
	}

	if user.TwoFactorEnabled {
		return nil, apperrors.BadRequest("two-factor authentication is already enabled")
	}

	secret := generateTOTPSecret()
	user.TwoFactorSecret = secret

	if err := s.repo.UpdateUser(user); err != nil {
		return nil, apperrors.InternalServerError("failed to save 2FA secret")
	}

	qrCodeURL := fmt.Sprintf(
		"otpauth://totp/SahiToplusMS:%s?secret=%s&issuer=SahiToplusMS",
		user.Email,
		secret,
	)

	return &Enable2FAResponse{
		Secret:    secret,
		QRCodeURL: qrCodeURL,
	}, nil
}

func (s *Service) Verify2FA(userID uint, code string) error {
	user, err := s.repo.FindUserByID(userID)
	if err != nil {
		return apperrors.NotFound("user not found")
	}

	if user.TwoFactorSecret == "" {
		return apperrors.BadRequest("2FA has not been initiated. Call enable first")
	}

	if !validateTOTP(user.TwoFactorSecret, code) {
		return apperrors.BadRequest("invalid 2FA code")
	}

	user.TwoFactorEnabled = true
	if err := s.repo.UpdateUser(user); err != nil {
		return apperrors.InternalServerError("failed to enable 2FA")
	}

	return nil
}

func (s *Service) Disable2FA(userID uint, code string) error {
	user, err := s.repo.FindUserByID(userID)
	if err != nil {
		return apperrors.NotFound("user not found")
	}

	if !user.TwoFactorEnabled {
		return apperrors.BadRequest("two-factor authentication is not enabled")
	}

	if !validateTOTP(user.TwoFactorSecret, code) {
		return apperrors.BadRequest("invalid 2FA code")
	}

	user.TwoFactorEnabled = false
	user.TwoFactorSecret = ""
	if err := s.repo.UpdateUser(user); err != nil {
		return apperrors.InternalServerError("failed to disable 2FA")
	}

	return nil
}

func (s *Service) generateAccessToken(user *models.User) (string, int64, error) {
	expiry := time.Duration(s.config.AccessExpiry) * time.Minute
	claims := &Claims{
		UserID:      user.ID,
		AccountID:   user.AccountID,
		AccountType: string(user.Account.AccountType),
		Role:        user.Role,
		Email:       user.Email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(expiry)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Subject:   strconv.FormatUint(uint64(user.ID), 10),
			ID:        uuid.New().String(),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(s.config.JWTSecret))
	if err != nil {
		return "", 0, err
	}

	return tokenString, int64(expiry.Seconds()), nil
}

func (s *Service) generateRefreshToken(user *models.User, expiryMinutes int64) (string, error) {
	expiry := time.Duration(expiryMinutes) * time.Minute
	claims := &Claims{
		UserID:      user.ID,
		AccountID:   user.AccountID,
		AccountType: string(user.Account.AccountType),
		Role:        user.Role,
		Email:       user.Email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(expiry)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Subject:   strconv.FormatUint(uint64(user.ID), 10),
			ID:        uuid.New().String(),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(s.config.JWTRefreshSecret))
	if err != nil {
		return "", err
	}

	ctx := context.Background()
	tokenKey := fmt.Sprintf("refresh_token:%d:%s", user.ID, claims.ID)
	s.redis.Set(ctx, tokenKey, tokenString, expiry)

	return tokenString, nil
}

func (s *Service) validateRefreshToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(s.config.JWTRefreshSecret), nil
	})
	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}

	return nil, fmt.Errorf("invalid refresh token")
}

func ValidateAccessToken(tokenString, secret string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}

	return nil, fmt.Errorf("invalid access token")
}

func generateTOTPSecret() string {
	secret := make([]byte, 20)
	rand.Read(secret)
	return base32.StdEncoding.EncodeToString(secret)[:32]
}

func validateTOTP(secret, code string) bool {
	currentTime := time.Now().Unix() / 30

	for delta := int64(-1); delta <= 1; delta++ {
		timeStep := currentTime + delta
		expectedCode := generateTOTPCode(secret, timeStep)
		if code == expectedCode {
			return true
		}
	}
	return false
}

func generateTOTPCode(secret string, timeStep int64) string {
	timeBytes := make([]byte, 8)
	timeBytes[0] = byte(timeStep >> 56)
	timeBytes[1] = byte(timeStep >> 48)
	timeBytes[2] = byte(timeStep >> 40)
	timeBytes[3] = byte(timeStep >> 32)
	timeBytes[4] = byte(timeStep >> 24)
	timeBytes[5] = byte(timeStep >> 16)
	timeBytes[6] = byte(timeStep >> 8)
	timeBytes[7] = byte(timeStep)

	secretPadded := secret
	for len(secretPadded)%8 != 0 {
		secretPadded += "="
	}
	key, _ := base32.StdEncoding.DecodeString(strings.ToUpper(secretPadded))
	mac := hmac.New(sha1.New, key)
	mac.Write(timeBytes)
	hash := mac.Sum(nil)

	offset := hash[len(hash)-1] & 0x0F
	binary := int32((int32(hash[offset])&0x7f)<<24 |
		int32(hash[offset+1])<<16 |
		int32(hash[offset+2])<<8 |
		int32(hash[offset+3]))

	otp := binary % 1000000
	return fmt.Sprintf("%06d", otp)
}

func (s *Service) ActAs(callerUserID uint, targetUserID uint) (*LoginResponse, error) {
	caller, err := s.repo.FindUserByID(callerUserID)
	if err != nil {
		return nil, apperrors.Unauthorized("caller not found")
	}

	if caller.Role != "ADMIN" && caller.Role != "ANABAYI" {
		return nil, apperrors.Forbidden("only admin or ana bayi can act as another user")
	}

	target, err := s.repo.FindUserByID(targetUserID)
	if err != nil {
		return nil, apperrors.NotFound("target user not found")
	}

	accessToken, expiresIn, err := s.generateAccessToken(target)
	if err != nil {
		return nil, apperrors.InternalServerError("failed to generate access token")
	}

	refreshToken, err := s.generateRefreshToken(target, s.config.RefreshExpiry)
	if err != nil {
		return nil, apperrors.InternalServerError("failed to generate refresh token")
	}

	return &LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    expiresIn,
		User:         ToUserResponse(target),
	}, nil
}
