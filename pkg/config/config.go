package config

import (
	"os"
	"strings"

	"github.com/knadh/koanf/parsers/dotenv"
	"github.com/knadh/koanf/providers/confmap"
	"github.com/knadh/koanf/providers/env"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"

	"lythra.ai/pkg/registry"
)

const envFile = ".env"

type DefaultConfig struct {
	Config map[string]any
}

func NewConfig(svc registry.Service, defaults *DefaultConfig) (*koanf.Koanf, error) {
	prefix := svc.EnvPrefix + "_"
	k := koanf.New(".")

	if err := k.Load(confmap.Provider(defaults.Config, "."), nil); err != nil {
		return nil, err
	}

	keyMap := func(s string) string {
		return strings.ReplaceAll(strings.ToLower(strings.TrimPrefix(s, prefix)), "_", ".")
	}

	if _, err := os.Stat(envFile); err == nil {
		if err := k.Load(file.Provider(envFile), dotenv.ParserEnv(prefix, ".", keyMap)); err != nil {
			return nil, err
		}
	}

	if err := k.Load(env.Provider(prefix, ".", keyMap), nil); err != nil {
		return nil, err
	}

	return k, nil
}
