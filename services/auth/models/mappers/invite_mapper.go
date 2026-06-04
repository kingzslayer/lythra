package mappers

import (
	"lythra.ai/services/auth/models/db/postgres"
	"lythra.ai/services/auth/models/dto"
)

func ToPendingInviteResponse(inv *postgres.WorkspaceInvitation, workspaceName, inviterName string) dto.PendingInviteResponse {
	return dto.PendingInviteResponse{
		ID:            inv.ID.String(),
		WorkspaceID:   inv.WorkspaceID.String(),
		WorkspaceName: workspaceName,
		Role:          inv.Role,
		InvitedBy:     inv.InvitedBy.String(),
		InvitedByName: inviterName,
		ExpiresAt:     inv.ExpiresAt,
	}
}
