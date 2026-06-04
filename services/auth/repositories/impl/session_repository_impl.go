package impl

import (
	"context"
	"encoding/json"
	"time"

	"go.uber.org/zap"

	"lythra.ai/pkg/clients/redis"
	"lythra.ai/pkg/http/httperr"
	"lythra.ai/pkg/logger"
	"lythra.ai/pkg/middleware"
	"lythra.ai/pkg/utils"
	"lythra.ai/services/auth/config"
	"lythra.ai/services/auth/constants"
	"lythra.ai/services/auth/repositories"
)

type SessionRepositoryImpl struct {
	rdb *redis.Client
	cfg *config.SessionConfig
}

func NewSessionRepositoryImpl(rdb *redis.Client, cfg *config.SessionConfig) repositories.SessionRepository {
	return &SessionRepositoryImpl{rdb: rdb, cfg: cfg}
}

func (r *SessionRepositoryImpl) Create(ctx context.Context, userID string) (string, error) {
	token, err := utils.RandomToken()
	if err != nil {
		logger.Error(ctx, "session token generation failed", zap.Error(err))
		return "", httperr.From(err)
	}
	payload, err := json.Marshal(middleware.SessionRecord{UserID: userID, CreatedAt: time.Now().Unix()})
	if err != nil {
		logger.Error(ctx, "session payload marshal failed", zap.Error(err))
		return "", httperr.From(err)
	}
	ttl := time.Duration(min(r.cfg.SlidingSeconds(), r.cfg.CapSeconds())) * time.Second
	if err := r.rdb.Set(ctx, constants.SessionKeyPrefix+token, payload, ttl).Err(); err != nil {
		logger.Error(ctx, "session store failed", zap.Error(err))
		return "", httperr.From(err)
	}
	return token, nil
}

func (r *SessionRepositoryImpl) Delete(ctx context.Context, token string) error {
	if err := r.rdb.Del(ctx, constants.SessionKeyPrefix+token).Err(); err != nil {
		logger.Error(ctx, "session delete failed", zap.Error(err))
		return httperr.From(err)
	}
	return nil
}
