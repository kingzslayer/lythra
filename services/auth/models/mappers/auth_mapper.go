package mappers

import (
	"lythra.ai/services/auth/models/db/postgres"
	"lythra.ai/services/auth/models/dto"
)

func ToMeResponse(u *postgres.User) dto.MeResponse {
	if u == nil {
		return dto.MeResponse{}
	}
	return dto.MeResponse{
		ID:    u.ID.String(),
		Email: u.Email,
		Name:  u.Name,
	}
}

func ToUpdateProfileResponse(u *postgres.User) dto.UpdateProfileResponse {
	if u == nil {
		return dto.UpdateProfileResponse{}
	}
	return dto.UpdateProfileResponse{Name: u.Name}
}
