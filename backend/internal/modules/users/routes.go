package users

import "github.com/gofiber/fiber/v2"

func RegisterRoutes(router fiber.Router, handler *Handler) {
	users := router.Group("/users")
	users.Get("", handler.ListUsers)
	users.Post("", handler.CreateUser)
	users.Get("/:id", handler.GetUser)
	users.Put("/:id", handler.UpdateUser)
	users.Delete("/:id", handler.DeleteUser)
	users.Put("/:id/role", handler.AssignRole)
}
