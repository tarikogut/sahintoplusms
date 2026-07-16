package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/sahintoplusms/backend/internal/pkg/response"
)

func RequireRole(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRole, exists := c.Get("role")
		if !exists {
			response.Error(c, http.StatusForbidden, "role not found in context")
			c.Abort()
			return
		}

		roleStr, ok := userRole.(string)
		if !ok {
			response.Error(c, http.StatusForbidden, "invalid role type")
			c.Abort()
			return
		}

		for _, allowedRole := range roles {
			if roleStr == allowedRole {
				c.Next()
				return
			}
		}

		response.Error(c, http.StatusForbidden, "insufficient permissions")
		c.Abort()
	}
}

func RequireAccountType(types ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		accountType, exists := c.Get("account_type")
		if !exists {
			response.Error(c, http.StatusForbidden, "account type not found in context")
			c.Abort()
			return
		}

		typeStr, ok := accountType.(string)
		if !ok {
			response.Error(c, http.StatusForbidden, "invalid account type")
			c.Abort()
			return
		}

		for _, allowedType := range types {
			if typeStr == allowedType {
				c.Next()
				return
			}
		}

		response.Error(c, http.StatusForbidden, "account type not authorized")
		c.Abort()
	}
}

func RequireAdmin() gin.HandlerFunc {
	return RequireRole("ADMIN")
}

func RequireSuperAdmin() gin.HandlerFunc {
	return RequireRole("SUPER_ADMIN")
}

func RoleMiddleware(allowedRoles ...string) gin.HandlerFunc {
	return RequireRole(allowedRoles...)
}
