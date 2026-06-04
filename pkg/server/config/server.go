package config

import (
	"net"
	"strconv"
	"time"

	"github.com/knadh/koanf/v2"
)

const (
	defaultReadTimeoutSeconds     = 15
	defaultWriteTimeoutSeconds    = 15
	defaultIdleTimeoutSeconds     = 60
	defaultShutdownTimeoutSeconds = 10
)

type ServerConfig struct{ k *koanf.Koanf }

func NewServerConfig(k *koanf.Koanf) *ServerConfig { return &ServerConfig{k} }

func (c *ServerConfig) Host() string { return c.k.String("server.host") }

func (c *ServerConfig) Port() int { return c.k.Int("server.port") }

func (c *ServerConfig) Addr() string {
	return net.JoinHostPort(c.Host(), strconv.Itoa(c.Port()))
}

func (c *ServerConfig) ReadTimeout() time.Duration {
	return c.seconds("server.timeout.read", defaultReadTimeoutSeconds)
}

func (c *ServerConfig) WriteTimeout() time.Duration {
	return c.seconds("server.timeout.write", defaultWriteTimeoutSeconds)
}

func (c *ServerConfig) IdleTimeout() time.Duration {
	return c.seconds("server.timeout.idle", defaultIdleTimeoutSeconds)
}

func (c *ServerConfig) ShutdownTimeout() time.Duration {
	return c.seconds("server.timeout.shutdown", defaultShutdownTimeoutSeconds)
}

func (c *ServerConfig) seconds(key string, def int) time.Duration {
	v := c.k.Int(key)
	if v <= 0 {
		v = def
	}
	return time.Duration(v) * time.Second
}
