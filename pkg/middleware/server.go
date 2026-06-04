package middleware

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"lythra.ai/pkg/http/httperr"
	"lythra.ai/pkg/http/httpx"
	"lythra.ai/pkg/logger"
)

func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				err, ok := r.(error)
				if !ok {
					err = fmt.Errorf("panic: %v", r)
				}
				logger.Error(c.Request.Context(), "panic recovered",
					zap.Error(err),
					zap.Stack("stack"),
					zap.String("path", c.Request.URL.Path),
				)
				if c.Writer.Written() {
					c.Abort()
				} else {
					httpx.Error(c, err)
				}
			}
		}()
		c.Next()
	}
}

func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		h := c.Writer.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		c.Next()
	}
}

func IPBlocking(blocked []string) gin.HandlerFunc {
	set := make(map[string]struct{}, len(blocked))
	for _, ip := range blocked {
		set[ip] = struct{}{}
	}
	return func(c *gin.Context) {
		if _, ok := set[c.ClientIP()]; ok {
			httpx.Error(c, httperr.New("Forbidden", http.StatusForbidden))
			return
		}
		c.Next()
	}
}
