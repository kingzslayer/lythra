package utils

import (
	"lythra.ai/pkg/middleware"
	"lythra.ai/services/auth/config"
	"lythra.ai/services/auth/constants"
)

func SessionOptions(cfg *config.SessionConfig) middleware.SessionOptions {
	return middleware.SessionOptions{
		KeyPrefix:      constants.SessionKeyPrefix,
		SlidingSeconds: cfg.SlidingSeconds(),
		CapSeconds:     cfg.CapSeconds(),
	}
}
