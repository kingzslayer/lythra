package config

import (
	"time"

	"github.com/knadh/koanf/v2"
)

type InvitationConfig struct {
	k *koanf.Koanf
}

func NewInvitationConfig(k *koanf.Koanf) *InvitationConfig {
	return &InvitationConfig{k: k}
}

func (c *InvitationConfig) TTL() time.Duration {
	return time.Duration(c.k.Int("invitation.ttl.hours")) * time.Hour
}

func (c *InvitationConfig) MaxPerWorkspacePerDay() int {
	return c.k.Int("invitation.max.per.workspace.per.day")
}

func (c *InvitationConfig) AcceptPath() string { return c.k.String("invitation.accept.path") }
