package middleware

import (
	"github.com/gofiber/fiber/v2"

	"github.com/sahintoplusms/backend/internal/pkg/response"
)

func RequireRole(roles ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userRole := c.Locals("role")
		if userRole == nil {
			return response.Error(c, fiber.StatusForbidden, "role not found in context")
		}

		roleStr, ok := userRole.(string)
		if !ok {
			return response.Error(c, fiber.StatusForbidden, "invalid role type")
		}

		for _, allowedRole := range roles {
			if roleStr == allowedRole {
				return c.Next()
			}
		}

		return response.Error(c, fiber.StatusForbidden, "insufficient permissions")
	}
}

func RequireAccountType(types ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		accountType := c.Locals("account_type")
		if accountType == nil {
			return response.Error(c, fiber.StatusForbidden, "account type not found in context")
		}

		typeStr, ok := accountType.(string)
		if !ok {
			return response.Error(c, fiber.StatusForbidden, "invalid account type")
		}

		for _, allowedType := range types {
			if typeStr == allowedType {
				return c.Next()
			}
		}

		return response.Error(c, fiber.StatusForbidden, "account type not authorized")
	}
}

func RequireAdmin() fiber.Handler {
	return RequireRole("ADMIN")
}

func RequireSuperAdmin() fiber.Handler {
	return RequireRole("SUPER_ADMIN")
}

func RoleMiddleware(allowedRoles ...string) fiber.Handler {
	return RequireRole(allowedRoles...)
}
