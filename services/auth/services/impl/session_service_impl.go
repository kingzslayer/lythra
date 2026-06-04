package impl

import (
	"context"

	"go.uber.org/zap"

	"lythra.ai/pkg/http/httperr"
	"lythra.ai/pkg/logger"
	"lythra.ai/services/auth/repositories"
	"lythra.ai/services/auth/services"
)

type SessionServiceImpl struct {
	sessions repositories.SessionRepository
}

func NewSessionServiceImpl(sessions repositories.SessionRepository) services.SessionService {
	return &SessionServiceImpl{sessions: sessions}
}

func (s *SessionServiceImpl) Issue(ctx context.Context, userID string) (string, error) {
	token, err := s.sessions.Create(ctx, userID)
	if err != nil {
		logger.Error(ctx, "session issue failed", zap.String("user_id", userID), zap.Error(err))
		return "", httperr.From(err)
	}
	return token, nil
}

func (s *SessionServiceImpl) Logout(ctx context.Context, token string) error {
	if err := s.sessions.Delete(ctx, token); err != nil {
		logger.Error(ctx, "session logout failed", zap.Error(err))
		return httperr.From(err)
	}
	return nil
}
