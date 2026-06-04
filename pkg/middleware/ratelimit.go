package middleware

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	gredis "lythra.ai/pkg/clients/redis"
	"lythra.ai/pkg/http/httperr"
	"lythra.ai/pkg/http/httpx"
	"lythra.ai/pkg/logger"
	"lythra.ai/pkg/scope"
	"lythra.ai/pkg/server/config"
)

func RateLimit(rdb *gredis.Client, name string, rl *config.RateLimitConfig) gin.HandlerFunc {
	windowSecs := int64(rl.WindowSeconds())
	return func(c *gin.Context) {
		if c.Request.URL.Path == "/health" {
			c.Next()
			return
		}

		ctx := c.Request.Context()

		key, limit := "ip:"+c.ClientIP(), rl.IPRequests()
		if uid, ok := scope.User(ctx); ok {
			key, limit = "user:"+uid.String(), rl.UserRequests()
		}

		now := time.Now().Unix()
		windowStart := (now / windowSecs) * windowSecs
		redisKey := fmt.Sprintf("ratelimit:%s:%s:%d", name, key, windowStart)

		count, err := rdb.Incr(ctx, redisKey).Result()
		if err != nil {
			logger.Warn(ctx, "ratelimit incr failed", zap.Error(err))
			c.Next()
			return
		}
		if count == 1 {
			rdb.SafeExpire(ctx, redisKey, time.Duration(windowSecs+10)*time.Second)
		}

		windowEnd := windowStart + windowSecs
		c.Header("X-RateLimit-Limit", fmt.Sprintf("%d", limit))
		c.Header("X-RateLimit-Reset", fmt.Sprintf("%d", windowEnd))

		if count > int64(limit) {
			c.Header("X-RateLimit-Remaining", "0")
			c.Header("Retry-After", fmt.Sprintf("%d", windowEnd-now))
			httpx.Error(c, httperr.New("Rate limit exceeded", http.StatusTooManyRequests))
			return
		}
		c.Header("X-RateLimit-Remaining", fmt.Sprintf("%d", int64(limit)-count))
		c.Next()
	}
}
