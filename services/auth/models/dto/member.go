package dto

import (
	"time"

	"lythra.ai/services/auth/models/enum"
)

type MemberResponse struct {
	UserID   string    `json:"user_id"`
	Email    string    `json:"email"`
	Name     string    `json:"name"`
	Role     enum.Role `json:"role"`
	JoinedAt time.Time `json:"joined_at"`
}

type ListMembersResponse struct {
	Members []MemberResponse `json:"members"`
}

type ChangeRoleRequest struct {
	Role enum.Role `json:"role" binding:"required"`
}

type ChangeRoleResponse struct {
	UserID string    `json:"user_id"`
	Role   enum.Role `json:"role"`
}
