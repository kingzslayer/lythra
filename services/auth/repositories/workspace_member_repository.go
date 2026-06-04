package repositories

import (
	"context"

	"github.com/google/uuid"

	"lythra.ai/services/auth/models/db/postgres"
	"lythra.ai/services/auth/models/enum"
)

type WorkspaceMemberRepository interface {
	Create(ctx context.Context, m *postgres.WorkspaceMember) error
	GetByWorkspaceAndUser(ctx context.Context, workspaceID, userID uuid.UUID) (*postgres.WorkspaceMember, error)
	ListByWorkspace(ctx context.Context, workspaceID uuid.UUID) ([]postgres.WorkspaceMember, error)
	ListUsersForWorkspace(ctx context.Context, workspaceID uuid.UUID, userIDs []uuid.UUID) ([]postgres.User, error)
	CountOwners(ctx context.Context, workspaceID uuid.UUID) (int64, error)
	UpdateRole(ctx context.Context, workspaceID, userID uuid.UUID, role enum.Role, actor uuid.UUID) error
	SoftDelete(ctx context.Context, workspaceID, userID uuid.UUID) error
	SoftDeleteByWorkspace(ctx context.Context, workspaceID uuid.UUID) error
	DeleteByWorkspace(ctx context.Context, workspaceID uuid.UUID) error
}
