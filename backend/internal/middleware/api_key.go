package middleware

import (
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"

	"github.com/sahintoplusms/backend/internal/models"
	"github.com/sahintoplusms/backend/internal/pkg/response"
)

func APIKeyMiddleware(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		apiKey := c.Get("X-API-Key")
		if apiKey == "" {
			apiKey = c.Query("api_key")
		}

		if apiKey == "" {
			return response.Unauthorized(c, "API key required")
		}

		parts := strings.SplitN(apiKey, ".", 2)
		if len(parts) != 2 {
			return response.Unauthorized(c, "invalid API key format")
		}

		keyPrefix := parts[0]
		keySecret := parts[1]

		var apiKeyRecord models.APIKey
		err := db.Where("key = ? AND is_active = ?", keyPrefix, true).First(&apiKeyRecord).Error
		if err != nil {
			return response.Unauthorized(c, "invalid API key")
		}

		if apiKeyRecord.ExpiresAt != nil && apiKeyRecord.ExpiresAt.Before(time.Now()) {
			return response.Unauthorized(c, "API key has expired")
		}

		if apiKeyRecord.Secret != keySecret {
			return response.Unauthorized(c, "invalid API key credentials")
		}

		now := time.Now()
		db.Model(&apiKeyRecord).Update("last_used_at", &now)

		c.Locals("account_id", apiKeyRecord.AccountID)
		c.Locals("api_key_id", apiKeyRecord.ID)

		return c.Next()
	}
}

func OptionalAPIKeyMiddleware(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		apiKey := c.Get("X-API-Key")
		if apiKey == "" {
			return c.Next()
		}

		return APIKeyMiddleware(db)(c)
	}
}
