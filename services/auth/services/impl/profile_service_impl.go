package impl

import (
	"context"

	"go.uber.org/zap"

	"lythra.ai/pkg/http/httperr"
	"lythra.ai/pkg/logger"
	"lythra.ai/pkg/utils"
	"lythra.ai/services/auth/models/db/postgres"
	"lythra.ai/services/auth/models/dto"
	"lythra.ai/services/auth/repositories"
	"lythra.ai/services/auth/services"
)

type ProfileServiceImpl struct {
	users repositories.UserRepository
}

func NewProfileServiceImpl(users repositories.UserRepository) services.ProfileService {
	return &ProfileServiceImpl{users: users}
}

func (s *ProfileServiceImpl) Get(ctx context.Context, userID string) (*postgres.User, error) {
	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		logger.Error(ctx, "profile get failed", zap.String("user_id", userID), zap.Error(err))
		return nil, httperr.From(err)
	}
	return user, nil
}

func (s *ProfileServiceImpl) Update(ctx context.Context, userID string, in dto.UpdateProfileRequest) (*postgres.User, error) {
	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		logger.Error(ctx, "profile update: get user failed", zap.String("user_id", userID), zap.Error(err))
		return nil, httperr.From(err)
	}

	before := user.AuditFields()
	if in.Name != "" {
		user.Name = in.Name
	}

	changes := utils.Diff(before, user.AuditFields())
	if len(changes) == 0 {
		logger.Info(ctx, "profile update: no changes", zap.String("user_id", userID))
		return user, nil
	}

	if err := s.users.Update(ctx, user); err != nil {
		logger.Error(ctx, "profile update: save failed", zap.String("user_id", userID), zap.Error(err))
		return nil, httperr.From(err)
	}

	logger.Info(ctx, "profile updated", zap.String("user_id", userID), zap.Any("changes", changes))
	return user, nil
}
