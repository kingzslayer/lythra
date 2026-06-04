package services

import (
	"context"

	"github.com/google/uuid"

	"lythra.ai/services/auth/models/db/postgres"
	"lythra.ai/services/auth/models/dto"
)

type WorkspaceService interface {
	List(ctx context.Context, userID uuid.UUID) ([]dto.WorkspaceWithRoleResponse, error)
	Get(ctx context.Context, workspaceID uuid.UUID) (*postgres.Workspace, error)
	Create(ctx context.Context, actorID uuid.UUID, in dto.CreateWorkspaceRequest) (*postgres.Workspace, error)
	Update(ctx context.Context, workspaceID uuid.UUID, in dto.UpdateWorkspaceRequest) (*postgres.Workspace, error)
	Delete(ctx context.Context, workspaceID uuid.UUID, in dto.DeleteWorkspaceRequest) error
}
