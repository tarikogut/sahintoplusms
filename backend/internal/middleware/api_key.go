package middleware

import (
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/sahintoplusms/backend/internal/models"
	"github.com/sahintoplusms/backend/internal/pkg/response"
)

func APIKeyMiddleware(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		apiKey := c.GetHeader("X-API-Key")
		if apiKey == "" {
			apiKey = c.Query("api_key")
		}

		if apiKey == "" {
			response.Unauthorized(c, "API key required")
			c.Abort()
			return
		}

		parts := strings.SplitN(apiKey, ".", 2)
		if len(parts) != 2 {
			response.Unauthorized(c, "invalid API key format")
			c.Abort()
			return
		}

		keyPrefix := parts[0]
		keySecret := parts[1]

		var apiKeyRecord models.APIKey
		err := db.Where("key = ? AND is_active = ?", keyPrefix, true).First(&apiKeyRecord).Error
		if err != nil {
			response.Unauthorized(c, "invalid API key")
			c.Abort()
			return
		}

		if apiKeyRecord.ExpiresAt != nil && apiKeyRecord.ExpiresAt.Before(time.Now()) {
			response.Unauthorized(c, "API key has expired")
			c.Abort()
			return
		}

		if apiKeyRecord.Secret != keySecret {
			response.Unauthorized(c, "invalid API key credentials")
			c.Abort()
			return
		}

		now := time.Now()
		db.Model(&apiKeyRecord).Update("last_used_at", &now)

		c.Set("account_id", apiKeyRecord.AccountID)
		c.Set("api_key_id", apiKeyRecord.ID)

		c.Next()
	}
}

func OptionalAPIKeyMiddleware(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		apiKey := c.GetHeader("X-API-Key")
		if apiKey == "" {
			c.Next()
			return
		}

		APIKeyMiddleware(db)(c)
	}
}
