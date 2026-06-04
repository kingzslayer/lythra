package dto

import (
	"time"

	"lythra.ai/services/auth/models/enum"
)

type SendInviteRequest struct {
	Email string    `json:"email" binding:"required,email"`
	Role  enum.Role `json:"role" binding:"required"`
}

type SendInviteResponse struct {
	Status string `json:"status"`
}

type RespondInviteRequest struct {
	Token  string                `json:"token" binding:"required"`
	Action enum.InvitationAction `json:"action" binding:"required"`
}

type RespondInviteResponse struct {
	Status      string `json:"status"`
	WorkspaceID string `json:"workspace_id,omitempty"`
}

type PendingInviteResponse struct {
	ID            string    `json:"id"`
	WorkspaceID   string    `json:"workspace_id"`
	WorkspaceName string    `json:"workspace_name"`
	Role          enum.Role `json:"role"`
	InvitedBy     string    `json:"invited_by"`
	InvitedByName string    `json:"invited_by_name"`
	ExpiresAt     time.Time `json:"expires_at"`
}

type ListPendingInvitesResponse struct {
	Invites []PendingInviteResponse `json:"invites"`
}
