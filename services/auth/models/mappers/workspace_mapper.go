package mappers

import (
	"lythra.ai/services/auth/models/db/postgres"
	"lythra.ai/services/auth/models/dto"
	"lythra.ai/services/auth/models/enum"
)

func ToWorkspaceResponse(w *postgres.Workspace) dto.WorkspaceResponse {
	return dto.WorkspaceResponse{
		ID:     w.ID.String(),
		Name:   w.Name,
		Status: w.Status,
	}
}

func ToWorkspaceWithRoleResponse(w *postgres.Workspace, role enum.Role) dto.WorkspaceWithRoleResponse {
	return dto.WorkspaceWithRoleResponse{
		ID:     w.ID.String(),
		Name:   w.Name,
		Status: w.Status,
		Role:   role,
	}
}
