package config

import "github.com/knadh/koanf/v2"

type SessionConfig struct{ k *koanf.Koanf }

func NewSessionConfig(k *koanf.Koanf) *SessionConfig { return &SessionConfig{k} }

func (c *SessionConfig) SlidingSeconds() int { return c.k.Int("session.sliding.seconds") }

func (c *SessionConfig) CapSeconds() int { return c.k.Int("session.cap.seconds") }
