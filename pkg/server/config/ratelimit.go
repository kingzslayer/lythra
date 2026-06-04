package config

import "github.com/knadh/koanf/v2"

const (
	defaultRateLimitUserRequests  = 600
	defaultRateLimitIPRequests    = 120
	defaultRateLimitWindowSeconds = 60
)

type RateLimitConfig struct{ k *koanf.Koanf }

func NewRateLimitConfig(k *koanf.Koanf) *RateLimitConfig { return &RateLimitConfig{k} }

func (c *RateLimitConfig) UserRequests() int {
	if v := c.k.Int("ratelimit.user.requests"); v > 0 {
		return v
	}
	return defaultRateLimitUserRequests
}

func (c *RateLimitConfig) IPRequests() int {
	if v := c.k.Int("ratelimit.ip.requests"); v > 0 {
		return v
	}
	return defaultRateLimitIPRequests
}

func (c *RateLimitConfig) WindowSeconds() int {
	if v := c.k.Int("ratelimit.window.seconds"); v > 0 {
		return v
	}
	return defaultRateLimitWindowSeconds
}
