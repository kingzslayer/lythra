package postgres

import (
	"time"

	"github.com/google/uuid"

	"lythra.ai/pkg/orm"
	"lythra.ai/services/auth/models/enum"
)

type WorkspaceInvitation struct {
	ID             uuid.UUID             `gorm:"column:id;type:uuid;default:gen_random_uuid();primaryKey"`
	WorkspaceID    uuid.UUID             `gorm:"column:workspace_id;type:uuid;not null;index:idx_workspace_invitations_workspace_id"`
	Email          string                `gorm:"column:email;type:text;not null;index:idx_workspace_invitations_email_status,priority:1"`
	Role           enum.Role             `gorm:"column:role;type:text;not null;check:role IN ('owner','admin','member')"`
	TokenHash      string                `gorm:"column:token_hash;type:text;not null;uniqueIndex:idx_workspace_invitations_token_hash"`
	Status         enum.InvitationStatus `gorm:"column:status;type:text;not null;default:pending;check:status IN ('pending','accepted','rejected','revoked','expired');index:idx_workspace_invitations_email_status,priority:2"`
	InvitedBy      uuid.UUID             `gorm:"column:invited_by;type:uuid;not null"`
	ExpiresAt      time.Time             `gorm:"column:expires_at;type:timestamptz;not null"`
	AcceptedUserID *uuid.UUID            `gorm:"column:accepted_user_id;type:uuid"`
	AcceptedAt     *time.Time            `gorm:"column:accepted_at;type:timestamptz"`
	RejectedAt     *time.Time            `gorm:"column:rejected_at;type:timestamptz"`
	RevokedAt      *time.Time            `gorm:"column:revoked_at;type:timestamptz"`
	orm.BaseAudit
}

func (WorkspaceInvitation) TableName() string { return "workspace_invitations" }
