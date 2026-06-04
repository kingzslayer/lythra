package postgres

import (
	"github.com/google/uuid"

	"lythra.ai/pkg/orm"
	"lythra.ai/services/auth/models/enum"
)

type WorkspaceMember struct {
	ID          uuid.UUID `gorm:"column:id;type:uuid;default:gen_random_uuid();primaryKey"`
	WorkspaceID uuid.UUID `gorm:"column:workspace_id;type:uuid;not null;index:idx_workspace_members_workspace_id_role,priority:1;uniqueIndex:uniq_workspace_members_active,priority:1,where:deleted_at IS NULL"`
	UserID      uuid.UUID `gorm:"column:user_id;type:uuid;not null;index:idx_workspace_members_user_id;uniqueIndex:uniq_workspace_members_active,priority:2,where:deleted_at IS NULL"`
	Role        enum.Role `gorm:"column:role;type:text;not null;check:role IN ('owner','admin','member');index:idx_workspace_members_workspace_id_role,priority:2"`
	orm.FullAudit
}

func (WorkspaceMember) TableName() string { return "workspace_members" }

func (m WorkspaceMember) AuditFields() map[string]any {
	return map[string]any{
		"role": string(m.Role),
	}
}
