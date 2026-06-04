package injection

import (
	"lythra.ai/pkg/config"
	"lythra.ai/pkg/registry"
)

func ProvideDefaultConfig() (defaults *config.DefaultConfig, err error) {
	defaults = &config.DefaultConfig{
		Config: map[string]any{
			"env": "development",
			"server": map[string]any{
				"host": "localhost",
				"port": registry.Auth.Port,
			},
			"postgres": map[string]any{"db": map[string]any{
				"host":     "localhost",
				"port":     5432,
				"user":     "lythra",
				"password": "lythra",
				"name":     "lythra",
				"ssl":      map[string]any{"mode": "disable"},
				"pool":     map[string]any{"max": map[string]any{"open": 25, "idle": 5}},
			}},
			"redis": map[string]any{"url": "redis://localhost:6379/0"},
			"google": map[string]any{
				"client":   map[string]any{"id": "", "secret": ""},
				"redirect": map[string]any{"url": "http://localhost:6000/auth/google/callback"},
				"scopes":   []string{"openid", "email", "profile"},
			},
			"app": map[string]any{
				"frontend": map[string]any{"auth": map[string]any{"callback": map[string]any{"path": "/auth/callback"}}},
			},
			"resend": map[string]any{
				"api":  map[string]any{"key": ""},
				"from": "no-reply@lythra.ai",
			},
			"session": map[string]any{
				"sliding": map[string]any{"seconds": 604800},
				"cap":     map[string]any{"seconds": 2592000},
			},
			"otp": map[string]any{
				"digits": 6,
				"ttl":    map[string]any{"seconds": 300},
				"max":    map[string]any{"per": map[string]any{"hour": 5}, "attempts": 5},
				"ip":     map[string]any{"max": map[string]any{"per": map[string]any{"hour": 30}}},
			},
			"security": map[string]any{
				"trusted": map[string]any{"proxies": []string{}},
			},
			"invitation": map[string]any{
				"ttl":    map[string]any{"hours": 24 * 7},
				"max":    map[string]any{"per": map[string]any{"workspace": map[string]any{"per": map[string]any{"day": 50}}}},
				"accept": map[string]any{"path": "/invite/accept"},
			},
		},
	}
	return
}
