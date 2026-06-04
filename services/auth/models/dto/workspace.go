package dto

import "lythra.ai/services/auth/models/enum"

type CreateWorkspaceRequest struct {
	Name string `json:"name" binding:"required,min=1,max=120"`
}

type UpdateWorkspaceRequest struct {
	Name string `json:"name" binding:"required,min=1,max=120"`
}

type DeleteWorkspaceRequest struct {
	ConfirmName string `json:"confirm_name" binding:"required"`
}

type WorkspaceResponse struct {
	ID     string               `json:"id"`
	Name   string               `json:"name"`
	Status enum.WorkspaceStatus `json:"status"`
}

type WorkspaceWithRoleResponse struct {
	ID     string               `json:"id"`
	Name   string               `json:"name"`
	Status enum.WorkspaceStatus `json:"status"`
	Role   enum.Role            `json:"role"`
}

type ListWorkspacesResponse struct {
	Workspaces []WorkspaceWithRoleResponse `json:"workspaces"`
}
