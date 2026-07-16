package pricing

import (
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.RouterGroup, handler *Handler, authMiddleware gin.HandlerFunc) {
	pricingGroup := router.Group("/pricing")
	pricingGroup.Use(authMiddleware)
	{
		pricingGroup.GET("/plans", handler.ListPlans)
		pricingGroup.GET("/plans/:id", handler.GetPlan)
		pricingGroup.POST("/plans", handler.CreatePlan)
		pricingGroup.PUT("/plans/:id", handler.UpdatePlan)
		pricingGroup.DELETE("/plans/:id", handler.DeletePlan)

		pricingGroup.GET("/account", handler.GetAccountPricing)
		pricingGroup.POST("/assign", handler.AssignPlan)
		pricingGroup.DELETE("/accounts/:account_id/plans/:plan_id", handler.RemoveAccountPricing)
		pricingGroup.GET("/accounts", handler.ListAccountPricings)
	}
}
