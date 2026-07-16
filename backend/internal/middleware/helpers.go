package middleware

import (
	"github.com/gofiber/fiber/v2"
)

func GetUserID(c *fiber.Ctx) uint {
	userID := c.Locals("user_id")
	if userID == nil {
		return 0
	}
	id, ok := userID.(uint)
	if !ok {
		return 0
	}
	return id
}

func GetUserRole(c *fiber.Ctx) string {
	role := c.Locals("role")
	if role == nil {
		return ""
	}
	r, ok := role.(string)
	if !ok {
		return ""
	}
	return r
}

func GetAccountID(c *fiber.Ctx) uint {
	accountID := c.Locals("account_id")
	if accountID == nil {
		return 0
	}
	id, ok := accountID.(uint)
	if !ok {
		return 0
	}
	return id
}

func GetAccountType(c *fiber.Ctx) string {
	accountType := c.Locals("account_type")
	if accountType == nil {
		return ""
	}
	t, ok := accountType.(string)
	if !ok {
		return ""
	}
	return t
}

func GetEmail(c *fiber.Ctx) string {
	email := c.Locals("email")
	if email == nil {
		return ""
	}
	e, ok := email.(string)
	if !ok {
		return ""
	}
	return e
}
