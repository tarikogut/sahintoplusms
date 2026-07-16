package middleware

import (
	"github.com/gin-gonic/gin"
)

func GetUserID(c *gin.Context) uint {
	userID, exists := c.Get("user_id")
	if !exists {
		return 0
	}
	id, ok := userID.(uint)
	if !ok {
		return 0
	}
	return id
}

func GetUserRole(c *gin.Context) string {
	role, exists := c.Get("role")
	if !exists {
		return ""
	}
	r, ok := role.(string)
	if !ok {
		return ""
	}
	return r
}

func GetAccountID(c *gin.Context) uint {
	accountID, exists := c.Get("account_id")
	if !exists {
		return 0
	}
	id, ok := accountID.(uint)
	if !ok {
		return 0
	}
	return id
}

func GetAccountType(c *gin.Context) string {
	accountType, exists := c.Get("account_type")
	if !exists {
		return ""
	}
	t, ok := accountType.(string)
	if !ok {
		return ""
	}
	return t
}

func GetEmail(c *gin.Context) string {
	email, exists := c.Get("email")
	if !exists {
		return ""
	}
	e, ok := email.(string)
	if !ok {
		return ""
	}
	return e
}
