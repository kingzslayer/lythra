package services

import (
	"context"

	"github.com/google/uuid"

	"lythra.ai/services/auth/models/dto"
	"lythra.ai/services/auth/models/enum"
)

type WorkspaceMemberService interface {
	List(ctx context.Context, workspaceID uuid.UUID) ([]dto.MemberResponse, error)
	ChangeRole(ctx context.Context, actorID, workspaceID, targetUserID uuid.UUID, newRole enum.Role) (enum.Role, error)
	Remove(ctx context.Context, actorID, workspaceID, targetUserID uuid.UUID) error
}
