package impl

import (
	"context"
	"errors"
	"time"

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

type WorkspaceInvitationRepositoryImpl struct {
	db *gorm.DB
}

func NewWorkspaceInvitationRepositoryImpl(db *gorm.DB) repositories.WorkspaceInvitationRepository {
	return &WorkspaceInvitationRepositoryImpl{db: db}
}

func (r *WorkspaceInvitationRepositoryImpl) Create(ctx context.Context, inv *postgres.WorkspaceInvitation) error {
	if err := orm.DB(ctx, r.db).Create(inv).Error; err != nil {
		logger.Error(ctx, "create workspace invitation failed", zap.Error(err))
		return httperr.From(err)
	}
	return nil
}

func (r *WorkspaceInvitationRepositoryImpl) GetByIDAcrossWorkspaces(ctx context.Context, inviteID uuid.UUID) (*postgres.WorkspaceInvitation, error) {
	var inv postgres.WorkspaceInvitation
	err := orm.DB(ctx, r.db).Where("id = ?", inviteID).First(&inv).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		logger.Warn(ctx, "invitation not found", zap.String("invite_id", inviteID.String()))
		return nil, errs.InviteNotFound
	}
	if err != nil {
		logger.Error(ctx, "get invitation across workspaces failed", zap.Error(err))
		return nil, httperr.From(err)
	}
	return &inv, nil
}

func (r *WorkspaceInvitationRepositoryImpl) GetPendingByWorkspaceAndEmail(ctx context.Context, workspaceID uuid.UUID, email string) (*postgres.WorkspaceInvitation, error) {
	var inv postgres.WorkspaceInvitation
	err := orm.DB(ctx, r.db).
		Where("workspace_id = ? AND lower(email) = lower(?) AND status = ?", workspaceID, email, enum.InvitationPending).
		First(&inv).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		logger.Warn(ctx, "pending invitation not found", zap.String("workspace_id", workspaceID.String()), zap.String("email", email))
		return nil, errs.InviteNotFound
	}
	if err != nil {
		logger.Error(ctx, "get pending invitation by workspace and email failed", zap.Error(err))
		return nil, httperr.From(err)
	}
	return &inv, nil
}

func (r *WorkspaceInvitationRepositoryImpl) ListPendingByEmail(ctx context.Context, email string, now time.Time) ([]postgres.WorkspaceInvitation, error) {
	var invites []postgres.WorkspaceInvitation
	err := orm.DB(ctx, r.db).
		Where("lower(email) = lower(?) AND status = ? AND expires_at > ?", email, enum.InvitationPending, now).
		Order("created_at DESC").
		Find(&invites).Error
	if err != nil {
		logger.Error(ctx, "list pending invitations by email failed", zap.Error(err))
		return nil, httperr.From(err)
	}
	return invites, nil
}

func (r *WorkspaceInvitationRepositoryImpl) MarkRejected(ctx context.Context, inviteID uuid.UUID, now time.Time) error {
	err := orm.DB(ctx, r.db).Model(&postgres.WorkspaceInvitation{}).
		Where("id = ?", inviteID).
		Updates(map[string]any{
			"status":      enum.InvitationRejected,
			"rejected_at": now,
		}).Error
	if err != nil {
		logger.Error(ctx, "mark invitation rejected failed", zap.Error(err))
		return httperr.From(err)
	}
	return nil
}

func (r *WorkspaceInvitationRepositoryImpl) MarkAccepted(ctx context.Context, inviteID, userID uuid.UUID, now time.Time) error {
	err := orm.DB(ctx, r.db).Model(&postgres.WorkspaceInvitation{}).
		Where("id = ?", inviteID).
		Updates(map[string]any{
			"status":           enum.InvitationAccepted,
			"accepted_user_id": userID,
			"accepted_at":      now,
		}).Error
	if err != nil {
		logger.Error(ctx, "mark invitation accepted failed", zap.Error(err))
		return httperr.From(err)
	}
	return nil
}

func (r *WorkspaceInvitationRepositoryImpl) GetByTokenHash(ctx context.Context, tokenHash string) (*postgres.WorkspaceInvitation, error) {
	var inv postgres.WorkspaceInvitation
	err := orm.DB(ctx, r.db).Where("token_hash = ?", tokenHash).First(&inv).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		logger.Warn(ctx, "invitation not found by token", zap.String("token_hash", tokenHash))
		return nil, errs.InviteNotFound
	}
	if err != nil {
		logger.Error(ctx, "get invitation by token hash failed", zap.Error(err))
		return nil, httperr.From(err)
	}
	return &inv, nil
}

func (r *WorkspaceInvitationRepositoryImpl) SoftDelete(ctx context.Context, inviteID uuid.UUID) error {
	if err := orm.DB(ctx, r.db).Where("id = ?", inviteID).Delete(&postgres.WorkspaceInvitation{}).Error; err != nil {
		logger.Error(ctx, "soft delete invitation failed", zap.Error(err))
		return httperr.From(err)
	}
	return nil
}

func (r *WorkspaceInvitationRepositoryImpl) SoftDeleteByWorkspace(ctx context.Context, workspaceID uuid.UUID) error {
	if err := orm.DB(ctx, r.db).Where("workspace_id = ?", workspaceID).Delete(&postgres.WorkspaceInvitation{}).Error; err != nil {
		logger.Error(ctx, "soft delete invitations by workspace failed", zap.Error(err))
		return httperr.From(err)
	}
	return nil
}

func (r *WorkspaceInvitationRepositoryImpl) DeleteByWorkspace(ctx context.Context, workspaceID uuid.UUID) error {
	if err := orm.DB(ctx, r.db).Unscoped().Where("workspace_id = ?", workspaceID).Delete(&postgres.WorkspaceInvitation{}).Error; err != nil {
		logger.Error(ctx, "delete invitations by workspace failed", zap.Error(err))
		return httperr.From(err)
	}
	return nil
}
