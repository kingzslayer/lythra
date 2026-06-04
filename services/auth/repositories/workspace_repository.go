package repositories

import (
	"context"

	"github.com/google/uuid"

	"lythra.ai/services/auth/models/db/postgres"
	"lythra.ai/services/auth/models/enum"
)

type WorkspaceRepository interface {
	Create(ctx context.Context, w *postgres.Workspace) error
	GetByID(ctx context.Context, workspaceID uuid.UUID) (*postgres.Workspace, error)
	ListByIDs(ctx context.Context, workspaceIDs []uuid.UUID) ([]postgres.Workspace, error)
	Update(ctx context.Context, w *postgres.Workspace) error
	SoftDelete(ctx context.Context, workspaceID uuid.UUID) error
	Delete(ctx context.Context, workspaceID uuid.UUID) error
	ListByUserID(ctx context.Context, userID uuid.UUID) ([]postgres.Workspace, map[uuid.UUID]enum.Role, error)
}
