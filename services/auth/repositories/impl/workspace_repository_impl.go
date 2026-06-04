package impl

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"lythra.ai/pkg/http/httperr"
	"lythra.ai/pkg/logger"
	"lythra.ai/pkg/orm"
	"lythra.ai/services/auth/errs"
	"lythra.ai/services/auth/models/db/postgres"
	"lythra.ai/services/auth/models/enum"
	"lythra.ai/services/auth/repositories"
)

type WorkspaceRepositoryImpl struct {
	db *gorm.DB
}

func NewWorkspaceRepositoryImpl(db *gorm.DB) repositories.WorkspaceRepository {
	return &WorkspaceRepositoryImpl{db: db}
}

func (r *WorkspaceRepositoryImpl) Create(ctx context.Context, w *postgres.Workspace) error {
	if err := orm.DB(ctx, r.db).Create(w).Error; err != nil {
		logger.Error(ctx, "create workspace failed", zap.Error(err))
		return httperr.From(err)
	}
	return nil
}

func (r *WorkspaceRepositoryImpl) GetByID(ctx context.Context, workspaceID uuid.UUID) (*postgres.Workspace, error) {
	var w postgres.Workspace
	err := orm.DB(ctx, r.db).Where("id = ?", workspaceID).First(&w).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		logger.Warn(ctx, "workspace not found", zap.String("workspace_id", workspaceID.String()))
		return nil, errs.WorkspaceNotFound
	}
	if err != nil {
		logger.Error(ctx, "get workspace by id failed", zap.Error(err))
		return nil, httperr.From(err)
	}
	return &w, nil
}

func (r *WorkspaceRepositoryImpl) ListByIDs(ctx context.Context, workspaceIDs []uuid.UUID) ([]postgres.Workspace, error) {
	if len(workspaceIDs) == 0 {
		return nil, nil
	}
	var workspaces []postgres.Workspace
	if err := orm.DB(ctx, r.db).Where("id IN ?", workspaceIDs).Find(&workspaces).Error; err != nil {
		logger.Error(ctx, "list workspaces by ids failed", zap.Error(err))
		return nil, httperr.From(err)
	}
	return workspaces, nil
}

func (r *WorkspaceRepositoryImpl) Update(ctx context.Context, w *postgres.Workspace) error {
	if err := orm.DB(ctx, r.db).Save(w).Error; err != nil {
		logger.Error(ctx, "update workspace failed", zap.Error(err))
		return httperr.From(err)
	}
	return nil
}

func (r *WorkspaceRepositoryImpl) SoftDelete(ctx context.Context, workspaceID uuid.UUID) error {
	if err := orm.DB(ctx, r.db).Where("id = ?", workspaceID).Delete(&postgres.Workspace{}).Error; err != nil {
		logger.Error(ctx, "soft delete workspace failed", zap.Error(err))
		return httperr.From(err)
	}
	return nil
}

func (r *WorkspaceRepositoryImpl) Delete(ctx context.Context, workspaceID uuid.UUID) error {
	if err := orm.DB(ctx, r.db).Unscoped().Where("id = ?", workspaceID).Delete(&postgres.Workspace{}).Error; err != nil {
		logger.Error(ctx, "delete workspace failed", zap.Error(err))
		return httperr.From(err)
	}
	return nil
}

func (r *WorkspaceRepositoryImpl) ListByUserID(ctx context.Context, userID uuid.UUID) ([]postgres.Workspace, map[uuid.UUID]enum.Role, error) {
	var members []postgres.WorkspaceMember
	err := orm.DB(ctx, r.db).Where("user_id = ?", userID).Find(&members).Error
	if err != nil {
		logger.Error(ctx, "list memberships by user failed", zap.Error(err))
		return nil, nil, httperr.From(err)
	}
	if len(members) == 0 {
		return nil, nil, nil
	}
	workspaceIDs := make([]uuid.UUID, 0, len(members))
	roles := make(map[uuid.UUID]enum.Role, len(members))
	for _, m := range members {
		workspaceIDs = append(workspaceIDs, m.WorkspaceID)
		roles[m.WorkspaceID] = m.Role
	}
	var workspaces []postgres.Workspace
	err = orm.DB(ctx, r.db).Where("id IN ?", workspaceIDs).Order("created_at ASC").Find(&workspaces).Error
	if err != nil {
		logger.Error(ctx, "list workspaces by ids failed", zap.Error(err))
		return nil, nil, httperr.From(err)
	}
	return workspaces, roles, nil
}
