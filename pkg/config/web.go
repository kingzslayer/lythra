package config

import "github.com/knadh/koanf/v2"

type WebConfig struct{ k *koanf.Koanf }

func NewWebConfig(k *koanf.Koanf) *WebConfig { return &WebConfig{k} }

func (c *WebConfig) AppBaseURL() string {
	if v := c.k.String("app.frontend.url"); v != "" {
		return v
	}
	return "http://localhost:3000"
}
