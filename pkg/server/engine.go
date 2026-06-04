package server

import (
	"context"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	gredis "lythra.ai/pkg/clients/redis"
	appconfig "lythra.ai/pkg/config"
	"lythra.ai/pkg/logger"
	"lythra.ai/pkg/middleware"
	"lythra.ai/pkg/server/config"
)

func NewEngine(env *appconfig.EnvConfig, rdb *gredis.Client, sec *config.SecurityConfig, rl *config.RateLimitConfig) (*gin.Engine, error) {
	if env.IsProduction() || env.IsStaging() {
		gin.SetMode(gin.ReleaseMode)
	}
	e := gin.New()
	e.RedirectTrailingSlash = false
	if err := e.SetTrustedProxies(sec.TrustedProxies()); err != nil {
		logger.Error(context.Background(), "set trusted proxies failed", zap.Error(err))
		return nil, err
	}
	e.Use(
		middleware.Recovery(),
		middleware.RequestContext(),
		middleware.RequestLogger(),
		middleware.SecurityHeaders(),
		middleware.IPBlocking(sec.BlockedIPs()),
		middleware.CORS(),
	)
	if rdb != nil {
		e.Use(middleware.RateLimit(rdb, "global", rl))
	}
	return e, nil
}
