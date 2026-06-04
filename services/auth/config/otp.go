package config

import "github.com/knadh/koanf/v2"

type OtpConfig struct{ k *koanf.Koanf }

func NewOtpConfig(k *koanf.Koanf) *OtpConfig { return &OtpConfig{k} }

func (c *OtpConfig) Digits() int { return c.k.Int("otp.digits") }

func (c *OtpConfig) TTLSeconds() int { return c.k.Int("otp.ttl.seconds") }

func (c *OtpConfig) MaxPerHour() int { return c.k.Int("otp.max.per.hour") }

func (c *OtpConfig) MaxPerHourPerIP() int { return c.k.Int("otp.ip.max.per.hour") }

func (c *OtpConfig) MaxAttempts() int { return c.k.Int("otp.max.attempts") }
