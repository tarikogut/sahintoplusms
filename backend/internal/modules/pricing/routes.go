package pricing

import (
	"github.com/gofiber/fiber/v2"
)

func RegisterRoutes(router fiber.Router, handler *Handler, authMiddleware fiber.Handler) {
	pricingGroup := router.Group("/pricing")
	pricingGroup.Use(authMiddleware)
	{
		pricingGroup.Get("/plans", handler.ListPlans)
		pricingGroup.Get("/plans/:id", handler.GetPlan)
		pricingGroup.Post("/plans", handler.CreatePlan)
		pricingGroup.Put("/plans/:id", handler.UpdatePlan)
		pricingGroup.Delete("/plans/:id", handler.DeletePlan)

		pricingGroup.Get("/account", handler.GetAccountPricing)
		pricingGroup.Post("/assign", handler.AssignPlan)
		pricingGroup.Delete("/accounts/:account_id/plans/:plan_id", handler.RemoveAccountPricing)
		pricingGroup.Get("/accounts", handler.ListAccountPricings)
	}
}
