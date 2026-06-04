package impl

import (
	"context"
	"errors"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"lythra.ai/pkg/http/httperr"
	"lythra.ai/pkg/logger"
	"lythra.ai/pkg/orm"
	"lythra.ai/services/auth/errs"
	"lythra.ai/services/auth/models/db/postgres"
	"lythra.ai/services/auth/repositories"
)

type UserRepositoryImpl struct {
	db *gorm.DB
}

func NewUserRepositoryImpl(db *gorm.DB) repositories.UserRepository {
	return &UserRepositoryImpl{db: db}
}

func (r *UserRepositoryImpl) GetByEmail(ctx context.Context, email string) (*postgres.User, error) {
	var user postgres.User
	err := orm.DB(ctx, r.db).Where("email = ?", email).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		logger.Warn(ctx, "user not found by email", zap.String("email", email))
		return nil, errs.UserNotFound
	}
	if err != nil {
		logger.Error(ctx, "get user by email failed", zap.Error(err))
		return nil, httperr.From(err)
	}
	return &user, nil
}

func (r *UserRepositoryImpl) GetByID(ctx context.Context, id string) (*postgres.User, error) {
	var user postgres.User
	err := orm.DB(ctx, r.db).Where("id = ?", id).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		logger.Warn(ctx, "user not found by id", zap.String("id", id))
		return nil, errs.UserNotFound
	}
	if err != nil {
		logger.Error(ctx, "get user by id failed", zap.Error(err))
		return nil, httperr.From(err)
	}
	return &user, nil
}

func (r *UserRepositoryImpl) ListByIDs(ctx context.Context, ids []string) ([]postgres.User, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var users []postgres.User
	if err := orm.DB(ctx, r.db).Where("id IN ?", ids).Find(&users).Error; err != nil {
		logger.Error(ctx, "list users by ids failed", zap.Error(err))
		return nil, httperr.From(err)
	}
	return users, nil
}

func (r *UserRepositoryImpl) Create(ctx context.Context, user *postgres.User) error {
	if err := orm.DB(ctx, r.db).Create(user).Error; err != nil {
		logger.Error(ctx, "create user failed", zap.Error(err))
		return httperr.From(err)
	}
	return nil
}

func (r *UserRepositoryImpl) Update(ctx context.Context, user *postgres.User) error {
	if err := orm.DB(ctx, r.db).Save(user).Error; err != nil {
		logger.Error(ctx, "update user failed", zap.Error(err))
		return httperr.From(err)
	}
	return nil
}
