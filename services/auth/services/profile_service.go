package services

import (
	"context"

	"lythra.ai/services/auth/models/db/postgres"
	"lythra.ai/services/auth/models/dto"
)

type ProfileService interface {
	Get(ctx context.Context, userID string) (*postgres.User, error)
	Update(ctx context.Context, userID string, in dto.UpdateProfileRequest) (*postgres.User, error)
}
