package middleware

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"

	"github.com/sahintoplusms/backend/internal/models"
)

func AuditMiddleware(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		method := c.Method()
		if method != "POST" && method != "PUT" && method != "DELETE" && method != "PATCH" {
			return c.Next()
		}

		start := time.Now()
		err := c.Next()
		latency := time.Since(start)

		userID, _ := c.Locals("user_id").(uint)

		resourceID := c.Params("id")

		status := "success"
		if c.Response().StatusCode() >= 400 {
			status = "error"
		}

		auditLog := models.AuditLog{
			UserID:     userID,
			Action:     method,
			Resource:   c.Path(),
			ResourceID: resourceID,
			Details:    "",
			IPAddress:  c.IP(),
			UserAgent:  c.Get(fiber.HeaderUserAgent),
			Status:     status,
			CreatedAt:  time.Now(),
		}

		go func() {
			db.Create(&auditLog)
		}()

		_ = latency
		return err
	}
}
