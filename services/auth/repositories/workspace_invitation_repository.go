package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"

	"lythra.ai/services/auth/models/db/postgres"
)

type WorkspaceInvitationRepository interface {
	Create(ctx context.Context, inv *postgres.WorkspaceInvitation) error
	GetByIDAcrossWorkspaces(ctx context.Context, inviteID uuid.UUID) (*postgres.WorkspaceInvitation, error)
	GetByTokenHash(ctx context.Context, tokenHash string) (*postgres.WorkspaceInvitation, error)
	GetPendingByWorkspaceAndEmail(ctx context.Context, workspaceID uuid.UUID, email string) (*postgres.WorkspaceInvitation, error)
	ListPendingByEmail(ctx context.Context, email string, now time.Time) ([]postgres.WorkspaceInvitation, error)
	MarkRejected(ctx context.Context, inviteID uuid.UUID, now time.Time) error
	MarkAccepted(ctx context.Context, inviteID, userID uuid.UUID, now time.Time) error
	SoftDelete(ctx context.Context, inviteID uuid.UUID) error
	SoftDeleteByWorkspace(ctx context.Context, workspaceID uuid.UUID) error
	DeleteByWorkspace(ctx context.Context, workspaceID uuid.UUID) error
}
