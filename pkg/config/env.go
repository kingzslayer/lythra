package config

import "github.com/knadh/koanf/v2"

type Env string

const (
	EnvDevelopment Env = "development"
	EnvStaging     Env = "staging"
	EnvProduction  Env = "production"
)

type EnvConfig struct{ k *koanf.Koanf }

func NewEnvConfig(k *koanf.Koanf) *EnvConfig { return &EnvConfig{k} }

func (c *EnvConfig) Env() Env { return Env(c.k.String("env")) }

func (c *EnvConfig) IsDevelopment() bool { return c.Env() == EnvDevelopment }

func (c *EnvConfig) IsStaging() bool { return c.Env() == EnvStaging }

func (c *EnvConfig) IsProduction() bool { return c.Env() == EnvProduction }
