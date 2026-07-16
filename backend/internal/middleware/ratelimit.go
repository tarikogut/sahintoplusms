package middleware

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"

	"github.com/sahintoplusms/backend/internal/pkg/response"
)

func RateLimitMiddleware(redisClient *redis.Client, rate int, window time.Duration) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := context.Background()
		key := fmt.Sprintf("rate_limit:%s:%s", c.IP(), c.Path())

		current, err := redisClient.Incr(ctx, key).Result()
		if err != nil {
			return c.Next()
		}

		if current == 1 {
			redisClient.Expire(ctx, key, window)
		}

		ttl, _ := redisClient.TTL(ctx, key).Result()

		c.Set("X-RateLimit-Limit", strconv.Itoa(rate))
		remaining := rate - int(current)
		if remaining < 0 {
			remaining = 0
		}
		c.Set("X-RateLimit-Remaining", strconv.Itoa(remaining))
		c.Set("X-RateLimit-Reset", strconv.FormatInt(time.Now().Add(ttl).Unix(), 10))

		if current > int64(rate) {
			c.Set("Retry-After", strconv.FormatInt(int64(ttl.Seconds()), 10))
			return response.TooManyRequests(c, "rate limit exceeded")
		}

		return c.Next()
	}
}

func RateLimitPerUserMiddleware(redisClient *redis.Client, rate int, window time.Duration) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userID := c.Locals("user_id")
		if userID == nil {
			return c.Next()
		}

		ctx := context.Background()
		key := fmt.Sprintf("rate_limit:user:%v:%s", userID, c.Path())

		current, err := redisClient.Incr(ctx, key).Result()
		if err != nil {
			return c.Next()
		}

		if current == 1 {
			redisClient.Expire(ctx, key, window)
		}

		ttl, _ := redisClient.TTL(ctx, key).Result()

		c.Set("X-RateLimit-Limit", strconv.Itoa(rate))
		remaining := rate - int(current)
		if remaining < 0 {
			remaining = 0
		}
		c.Set("X-RateLimit-Remaining", strconv.Itoa(remaining))
		c.Set("X-RateLimit-Reset", strconv.FormatInt(time.Now().Add(ttl).Unix(), 10))

		if current > int64(rate) {
			c.Set("Retry-After", strconv.FormatInt(int64(ttl.Seconds()), 10))
			return response.TooManyRequests(c, "rate limit exceeded")
		}

		return c.Next()
	}
}
