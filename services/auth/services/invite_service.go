package services

import (
	"context"

	"github.com/google/uuid"

	"lythra.ai/services/auth/models/dto"
)

type InviteService interface {
	Send(ctx context.Context, actorID, workspaceID uuid.UUID, in dto.SendInviteRequest) error
	ListPendingForUser(ctx context.Context, userID uuid.UUID) ([]dto.PendingInviteResponse, error)
	Respond(ctx context.Context, userID uuid.UUID, in dto.RespondInviteRequest) (dto.RespondInviteResponse, error)
}
