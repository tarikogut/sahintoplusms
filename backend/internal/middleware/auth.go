package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"

	"github.com/sahintoplusms/backend/internal/config"
	"github.com/sahintoplusms/backend/internal/models"
	"github.com/sahintoplusms/backend/internal/modules/auth"
	"github.com/sahintoplusms/backend/internal/pkg/response"
)

func AuthMiddleware(cfg *config.Config, db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return response.Unauthorized(c, "authorization header required")
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			return response.Unauthorized(c, "invalid authorization header format")
		}

		tokenString := parts[1]

		claims, err := auth.ValidateAccessToken(tokenString, cfg.JWTSecret)
		if err != nil {
			return response.Unauthorized(c, "invalid or expired access token")
		}

		c.Locals("user_id", claims.UserID)
		c.Locals("account_id", claims.AccountID)
		c.Locals("account_type", claims.AccountType)
		c.Locals("role", claims.Role)
		c.Locals("email", claims.Email)

		var account models.Account
		if err := db.First(&account, claims.AccountID).Error; err == nil {
			c.Locals("account", &account)
		}

		return c.Next()
	}
}

func OptionalAuthMiddleware(cfg *config.Config) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return c.Next()
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			return c.Next()
		}

		tokenString := parts[1]

		claims, err := auth.ValidateAccessToken(tokenString, cfg.JWTSecret)
		if err != nil {
			return c.Next()
		}

		c.Locals("user_id", claims.UserID)
		c.Locals("account_id", claims.AccountID)
		c.Locals("account_type", claims.AccountType)
		c.Locals("role", claims.Role)
		c.Locals("email", claims.Email)

		return c.Next()
	}
}
