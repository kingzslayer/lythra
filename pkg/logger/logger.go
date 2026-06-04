package logger

import (
	"strings"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"lythra.ai/pkg/config"
)

type Config struct {
	Env   config.Env `koanf:"env"`
	Level string     `koanf:"level"`
}

func NewLogger(cfg Config) (*zap.Logger, error) {
	level := resolveLogLevel(cfg)
	var zapCfg zap.Config
	if cfg.Env == config.EnvStaging || cfg.Env == config.EnvProduction {
		zapCfg = zap.Config{
			Level:       zap.NewAtomicLevelAt(level),
			Development: false,
			Sampling: &zap.SamplingConfig{
				Initial:    100,
				Thereafter: 100,
			},
			Encoding:         "json",
			EncoderConfig:    zap.NewProductionEncoderConfig(),
			OutputPaths:      []string{"stderr"},
			ErrorOutputPaths: []string{"stderr"},
		}
	} else {
		zapCfg = zap.Config{
			Level:            zap.NewAtomicLevelAt(level),
			Development:      true,
			Encoding:         "console",
			EncoderConfig:    zap.NewDevelopmentEncoderConfig(),
			OutputPaths:      []string{"stderr"},
			ErrorOutputPaths: []string{"stderr"},
		}
	}
	l, err := zapCfg.Build(zap.AddStacktrace(zapcore.PanicLevel))
	if err != nil {
		return nil, err
	}
	zap.ReplaceGlobals(l)
	return l, nil
}

func resolveLogLevel(cfg Config) zapcore.Level {
	level := zap.DebugLevel
	if cfg.Env == config.EnvProduction {
		level = zap.InfoLevel
	}
	switch strings.ToLower(cfg.Level) {
	case "debug":
		level = zap.DebugLevel
	case "info":
		level = zap.InfoLevel
	case "warn":
		level = zap.WarnLevel
	case "error":
		level = zap.ErrorLevel
	}
	return level
}
