package auth

import (
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(rg *gin.RouterGroup, h *Handler, authMiddleware gin.HandlerFunc) {
	auth := rg.Group("/auth")
	{
		auth.POST("/login", h.Login)
		auth.POST("/refresh", h.RefreshToken)
		auth.POST("/forgot-password", h.ForgotPassword)
		auth.POST("/reset-password", h.ResetPassword)

		protected := auth.Group("")
		protected.Use(authMiddleware)
		{
			protected.POST("/logout", h.Logout)
			protected.POST("/change-password", h.ChangePassword)
			protected.GET("/me", h.GetCurrentUser)
			protected.POST("/2fa/enable", h.Enable2FA)
			protected.POST("/2fa/verify", h.Verify2FA)
			protected.POST("/2fa/disable", h.Disable2FA)
		}
	}
}
