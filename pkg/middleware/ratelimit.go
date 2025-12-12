package middleware

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"

)

type RateLimitConfig struct {
	Limit  int
	Window time.Duration
}

func RateLimit(rdb *redis.Client, config RateLimitConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		// Prefix key Redis bisa diganti jika ingin spesifik per aplikasi, 
		// tapi "rl:" (Rate Limit) sudah cukup standar.
		key := fmt.Sprintf("rl:%s", ip)

		count, err := rdb.Incr(c.Request.Context(), key).Result()
		if err != nil {
			// Jika Redis down, kita biarkan request lewat (fail open)
			c.Next()
			return
		}

		// Jika ini request pertama, set durasi kadaluarsa
		if count == 1 {
			rdb.Expire(c.Request.Context(), key, config.Window)
		}

		remaining := int64(config.Limit) - count
		if remaining < 0 {
			remaining = 0
		}

		// Set Header informasi Rate Limit
		c.Header("X-RateLimit-Limit", strconv.Itoa(config.Limit))
		c.Header("X-RateLimit-Remaining", strconv.FormatInt(remaining, 10))

		// Block request jika melebihi limit
		if count > int64(config.Limit) {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": "Too many requests. Please slow down.",
			})
			return
		}

		c.Next()
	}
}