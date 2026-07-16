package middleware

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"

	"github.com/sahintoplusms/backend/internal/pkg/response"
)

func RateLimitMiddleware(redisClient *redis.Client, rate int, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := context.Background()
		key := fmt.Sprintf("rate_limit:%s:%s", c.ClientIP(), c.FullPath())

		current, err := redisClient.Incr(ctx, key).Result()
		if err != nil {
			c.Next()
			return
		}

		if current == 1 {
			redisClient.Expire(ctx, key, window)
		}

		ttl, _ := redisClient.TTL(ctx, key).Result()

		c.Header("X-RateLimit-Limit", strconv.Itoa(rate))
		remaining := rate - int(current)
		if remaining < 0 {
			remaining = 0
		}
		c.Header("X-RateLimit-Remaining", strconv.Itoa(remaining))
		c.Header("X-RateLimit-Reset", strconv.FormatInt(time.Now().Add(ttl).Unix(), 10))

		if current > int64(rate) {
			c.Header("Retry-After", strconv.FormatInt(int64(ttl.Seconds()), 10))
			response.TooManyRequests(c, "rate limit exceeded")
			c.Abort()
			return
		}

		c.Next()
	}
}

func RateLimitPerUserMiddleware(redisClient *redis.Client, rate int, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, exists := c.Get("user_id")
		if !exists {
			c.Next()
			return
		}

		ctx := context.Background()
		key := fmt.Sprintf("rate_limit:user:%v:%s", userID, c.FullPath())

		current, err := redisClient.Incr(ctx, key).Result()
		if err != nil {
			c.Next()
			return
		}

		if current == 1 {
			redisClient.Expire(ctx, key, window)
		}

		ttl, _ := redisClient.TTL(ctx, key).Result()

		c.Header("X-RateLimit-Limit", strconv.Itoa(rate))
		remaining := rate - int(current)
		if remaining < 0 {
			remaining = 0
		}
		c.Header("X-RateLimit-Remaining", strconv.Itoa(remaining))
		c.Header("X-RateLimit-Reset", strconv.FormatInt(time.Now().Add(ttl).Unix(), 10))

		if current > int64(rate) {
			c.Header("Retry-After", strconv.FormatInt(int64(ttl.Seconds()), 10))
			response.TooManyRequests(c, "rate limit exceeded")
			c.Abort()
			return
		}

		c.Next()
	}
}
