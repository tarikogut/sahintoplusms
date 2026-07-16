package middleware

import (
	"log"
	"time"

	"github.com/gofiber/fiber/v2"
)

func Logger() fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()
		path := c.Path()

		err := c.Next()

		latency := time.Since(start)
		status := c.Response().StatusCode()
		method := c.Method()
		clientIP := c.IP()

		log.Printf("[Fiber] %3d | %13v | %15s | %-7s %s",
			status, latency, clientIP, method, path)

		return err
	}
}
