package auth

import (
	"github.com/gofiber/fiber/v2"
)

func RegisterRoutes(router fiber.Router, h *Handler, authMiddleware fiber.Handler) {
	auth := router.Group("/auth")
	{
		auth.Post("/login", h.Login)
		auth.Post("/refresh", h.RefreshToken)
		auth.Post("/forgot-password", h.ForgotPassword)
		auth.Post("/reset-password", h.ResetPassword)

		protected := auth.Group("")
		protected.Use(authMiddleware)
		{
			protected.Post("/logout", h.Logout)
			protected.Post("/change-password", h.ChangePassword)
			protected.Get("/me", h.GetCurrentUser)
			protected.Post("/2fa/enable", h.Enable2FA)
			protected.Post("/2fa/verify", h.Verify2FA)
			protected.Post("/2fa/disable", h.Disable2FA)
			protected.Post("/act-as", h.ActAs)
		}
	}
}
