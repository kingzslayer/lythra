package config

import "github.com/knadh/koanf/v2"

type SecurityConfig struct{ k *koanf.Koanf }

func NewSecurityConfig(k *koanf.Koanf) *SecurityConfig { return &SecurityConfig{k} }

func (c *SecurityConfig) BlockedIPs() []string { return c.k.Strings("security.blocked.ips") }

func (c *SecurityConfig) TrustedProxies() []string { return c.k.Strings("security.trusted.proxies") }
