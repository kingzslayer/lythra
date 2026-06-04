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

type WorkspaceMemberRepositoryImpl struct {
	db *gorm.DB
}

func NewWorkspaceMemberRepositoryImpl(db *gorm.DB) repositories.WorkspaceMemberRepository {
	return &WorkspaceMemberRepositoryImpl{db: db}
}

func (r *WorkspaceMemberRepositoryImpl) Create(ctx context.Context, m *postgres.WorkspaceMember) error {
	if err := orm.DB(ctx, r.db).Create(m).Error; err != nil {
		logger.Error(ctx, "create workspace member failed", zap.Error(err))
		return httperr.From(err)
	}
	return nil
}

func (r *WorkspaceMemberRepositoryImpl) GetByWorkspaceAndUser(ctx context.Context, workspaceID, userID uuid.UUID) (*postgres.WorkspaceMember, error) {
	var m postgres.WorkspaceMember
	err := orm.DB(ctx, r.db).Where("workspace_id = ? AND user_id = ?", workspaceID, userID).First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		logger.Warn(ctx, "member not found",
			zap.String("workspace_id", workspaceID.String()),
			zap.String("user_id", userID.String()),
		)
		return nil, errs.MemberNotFound
	}
	if err != nil {
		logger.Error(ctx, "get workspace member failed", zap.Error(err))
		return nil, httperr.From(err)
	}
	return &m, nil
}

func (r *WorkspaceMemberRepositoryImpl) ListByWorkspace(ctx context.Context, workspaceID uuid.UUID) ([]postgres.WorkspaceMember, error) {
	var members []postgres.WorkspaceMember
	err := orm.DB(ctx, r.db).Where("workspace_id = ?", workspaceID).Order("created_at ASC").Find(&members).Error
	if err != nil {
		logger.Error(ctx, "list workspace members failed", zap.Error(err))
		return nil, httperr.From(err)
	}
	return members, nil
}

func (r *WorkspaceMemberRepositoryImpl) ListUsersForWorkspace(ctx context.Context, workspaceID uuid.UUID, userIDs []uuid.UUID) ([]postgres.User, error) {
	if len(userIDs) == 0 {
		return nil, nil
	}
	var users []postgres.User
	err := orm.DB(ctx, r.db).Where("id IN ?", userIDs).Find(&users).Error
	if err != nil {
		logger.Error(ctx, "list users for workspace failed", zap.Error(err))
		return nil, httperr.From(err)
	}
	return users, nil
}

func (r *WorkspaceMemberRepositoryImpl) CountOwners(ctx context.Context, workspaceID uuid.UUID) (int64, error) {
	var count int64
	err := orm.DB(ctx, r.db).Model(&postgres.WorkspaceMember{}).Where("workspace_id = ? AND role = ?", workspaceID, enum.RoleOwner).Count(&count).Error
	if err != nil {
		logger.Error(ctx, "count workspace owners failed", zap.Error(err))
		return 0, httperr.From(err)
	}
	return count, nil
}

func (r *WorkspaceMemberRepositoryImpl) UpdateRole(ctx context.Context, workspaceID, userID uuid.UUID, role enum.Role, actor uuid.UUID) error {
	err := orm.DB(ctx, r.db).Model(&postgres.WorkspaceMember{}).
		Where("workspace_id = ? AND user_id = ?", workspaceID, userID).
		Updates(map[string]any{
			"role":       role,
			"updated_by": actor,
		}).Error
	if err != nil {
		logger.Error(ctx, "update workspace member role failed", zap.Error(err))
		return httperr.From(err)
	}
	return nil
}

func (r *WorkspaceMemberRepositoryImpl) SoftDelete(ctx context.Context, workspaceID, userID uuid.UUID) error {
	err := orm.DB(ctx, r.db).Where("workspace_id = ? AND user_id = ?", workspaceID, userID).Delete(&postgres.WorkspaceMember{}).Error
	if err != nil {
		logger.Error(ctx, "soft delete workspace member failed", zap.Error(err))
		return httperr.From(err)
	}
	return nil
}

func (r *WorkspaceMemberRepositoryImpl) SoftDeleteByWorkspace(ctx context.Context, workspaceID uuid.UUID) error {
	if err := orm.DB(ctx, r.db).Where("workspace_id = ?", workspaceID).Delete(&postgres.WorkspaceMember{}).Error; err != nil {
		logger.Error(ctx, "soft delete workspace members failed", zap.Error(err))
		return httperr.From(err)
	}
	return nil
}

func (r *WorkspaceMemberRepositoryImpl) DeleteByWorkspace(ctx context.Context, workspaceID uuid.UUID) error {
	if err := orm.DB(ctx, r.db).Unscoped().Where("workspace_id = ?", workspaceID).Delete(&postgres.WorkspaceMember{}).Error; err != nil {
		logger.Error(ctx, "delete workspace members failed", zap.Error(err))
		return httperr.From(err)
	}
	return nil
}
