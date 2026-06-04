package postgres

import (
	"github.com/google/uuid"

	"lythra.ai/pkg/orm"
	"lythra.ai/services/auth/models/enum"
)

type Workspace struct {
	ID     uuid.UUID            `gorm:"column:id;type:uuid;default:gen_random_uuid();primaryKey"`
	Name   string               `gorm:"column:name;type:text;not null"`
	Status enum.WorkspaceStatus `gorm:"column:status;type:text;not null;default:active;check:status IN ('active','suspended','archived')"`
	orm.FullAudit
}

func (Workspace) TableName() string { return "workspaces" }

func (w Workspace) AuditFields() map[string]any {
	return map[string]any{
		"name":   w.Name,
		"status": string(w.Status),
	}
}
