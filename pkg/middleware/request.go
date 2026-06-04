package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"

	"lythra.ai/pkg/logger"
	"lythra.ai/pkg/scope"
)

const (
	headerRequestID = "X-Request-ID"
	headerTraceID   = "X-Trace-ID"
)

func RequestContext() gin.HandlerFunc {
	return func(c *gin.Context) {
		reqID := uuid.NewString()
		c.Header(headerRequestID, reqID)

		ctx := scope.WithRequestID(c.Request.Context(), reqID)

		if traceID := c.GetHeader(headerTraceID); traceID != "" {
			c.Header(headerTraceID, traceID)
			ctx = scope.WithTraceID(ctx, traceID)
		}

		c.Request = c.Request.WithContext(ctx)

		c.Next()
	}
}

func RequestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.URL.Path == "/health" {
			c.Next()
			return
		}

		start := time.Now()
		ctx := c.Request.Context()

		startFields := []zap.Field{
			zap.String("method", c.Request.Method),
			zap.String("path", c.Request.URL.Path),
			zap.String("client_ip", c.ClientIP()),
		}
		if uid := c.GetHeader(headerUserID); uid != "" {
			startFields = append(startFields, zap.String("user_id", uid))
		}
		if wid := c.GetHeader(headerWorkspaceID); wid != "" {
			startFields = append(startFields, zap.String("workspace_id", wid))
		}
		logger.Info(ctx, "request started", startFields...)

		c.Next()

		ctx = c.Request.Context()
		endFields := []zap.Field{
			zap.String("method", c.Request.Method),
			zap.String("path", c.Request.URL.Path),
			zap.String("client_ip", c.ClientIP()),
			zap.Int("status", c.Writer.Status()),
			zap.Int("bytes", c.Writer.Size()),
			zap.Duration("latency", time.Since(start)),
		}
		if uid, ok := scope.User(ctx); ok {
			endFields = append(endFields, zap.String("user_id", uid.String()))
		}
		if wid, ok := scope.Workspace(ctx); ok {
			endFields = append(endFields, zap.String("workspace_id", wid.String()))
		}
		if len(c.Errors) > 0 {
			endFields = append(endFields, zap.String("errors", c.Errors.String()))
		}
		logger.Info(ctx, "request completed", endFields...)
	}
}
