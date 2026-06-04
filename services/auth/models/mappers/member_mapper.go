package mappers

import (
	"lythra.ai/services/auth/models/db/postgres"
	"lythra.ai/services/auth/models/dto"
)

func ToMemberResponse(m *postgres.WorkspaceMember, u *postgres.User) dto.MemberResponse {
	return dto.MemberResponse{
		UserID:   m.UserID.String(),
		Email:    u.Email,
		Name:     u.Name,
		Role:     m.Role,
		JoinedAt: m.CreatedAt,
	}
}
