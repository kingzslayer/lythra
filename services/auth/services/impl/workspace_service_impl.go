package impl

import (
	"context"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"lythra.ai/pkg/logger"
	"lythra.ai/pkg/orm"
	"lythra.ai/services/auth/errs"
	"lythra.ai/services/auth/models/db/postgres"
	"lythra.ai/services/auth/models/dto"
	"lythra.ai/services/auth/models/enum"
	"lythra.ai/services/auth/models/mappers"
	"lythra.ai/services/auth/repositories"
	"lythra.ai/services/auth/services"
)

type WorkspaceServiceImpl struct {
	txMgr       *orm.TxManager
	workspaces  repositories.WorkspaceRepository
	members     repositories.WorkspaceMemberRepository
	invitations repositories.WorkspaceInvitationRepository
}

func NewWorkspaceServiceImpl(
	txMgr *orm.TxManager,
	workspaces repositories.WorkspaceRepository,
	members repositories.WorkspaceMemberRepository,
	invitations repositories.WorkspaceInvitationRepository,
) services.WorkspaceService {
	return &WorkspaceServiceImpl{txMgr: txMgr, workspaces: workspaces, members: members, invitations: invitations}
}

func (s *WorkspaceServiceImpl) List(ctx context.Context, userID uuid.UUID) ([]dto.WorkspaceWithRoleResponse, error) {
	workspaces, roles, err := s.workspaces.ListByUserID(ctx, userID)
	if err != nil {
		logger.Error(ctx, "workspace list failed", zap.String("user_id", userID.String()), zap.Error(err))
		return nil, err
	}
	out := make([]dto.WorkspaceWithRoleResponse, 0, len(workspaces))
	for i := range workspaces {
		w := workspaces[i]
		out = append(out, mappers.ToWorkspaceWithRoleResponse(&w, roles[w.ID]))
	}
	return out, nil
}

func (s *WorkspaceServiceImpl) Get(ctx context.Context, workspaceID uuid.UUID) (*postgres.Workspace, error) {
	w, err := s.workspaces.GetByID(ctx, workspaceID)
	if err != nil {
		logger.Error(ctx, "workspace get failed", zap.String("workspace_id", workspaceID.String()), zap.Error(err))
		return nil, err
	}
	return w, nil
}

func (s *WorkspaceServiceImpl) Create(ctx context.Context, actorID uuid.UUID, in dto.CreateWorkspaceRequest) (*postgres.Workspace, error) {
	w := &postgres.Workspace{
		Name:   in.Name,
		Status: enum.WorkspaceActive,
	}
	err := s.txMgr.Do(ctx, func(ctx context.Context) error {
		if err := s.workspaces.Create(ctx, w); err != nil {
			logger.Error(ctx, "workspace create: create workspace failed", zap.Error(err))
			return err
		}
		member := &postgres.WorkspaceMember{
			WorkspaceID: w.ID,
			UserID:      actorID,
			Role:        enum.RoleOwner,
		}
		if err := s.members.Create(ctx, member); err != nil {
			logger.Error(ctx, "workspace create: create owner member failed", zap.Error(err))
			return err
		}
		return nil
	})
	if err != nil {
		logger.Error(ctx, "workspace create tx failed", zap.String("actor_id", actorID.String()), zap.Error(err))
		return nil, err
	}
	return w, nil
}

func (s *WorkspaceServiceImpl) Update(ctx context.Context, workspaceID uuid.UUID, in dto.UpdateWorkspaceRequest) (*postgres.Workspace, error) {
	w, err := s.workspaces.GetByID(ctx, workspaceID)
	if err != nil {
		logger.Error(ctx, "workspace update: get failed", zap.String("workspace_id", workspaceID.String()), zap.Error(err))
		return nil, err
	}
	w.Name = in.Name
	if err := s.workspaces.Update(ctx, w); err != nil {
		logger.Error(ctx, "workspace update: save failed", zap.String("workspace_id", workspaceID.String()), zap.Error(err))
		return nil, err
	}
	return w, nil
}

func (s *WorkspaceServiceImpl) Delete(ctx context.Context, workspaceID uuid.UUID, in dto.DeleteWorkspaceRequest) error {
	w, err := s.workspaces.GetByID(ctx, workspaceID)
	if err != nil {
		logger.Error(ctx, "workspace delete: get failed", zap.String("workspace_id", workspaceID.String()), zap.Error(err))
		return err
	}
	if in.ConfirmName != w.Name {
		logger.Warn(ctx, "delete workspace confirm name mismatch", zap.String("workspace_id", workspaceID.String()))
		return errs.ConfirmNameMismatch
	}
	err = s.txMgr.Do(ctx, func(ctx context.Context) error {
		if err := s.workspaces.SoftDelete(ctx, workspaceID); err != nil {
			logger.Error(ctx, "workspace delete: soft delete workspace failed", zap.Error(err))
			return err
		}
		if err := s.members.SoftDeleteByWorkspace(ctx, workspaceID); err != nil {
			logger.Error(ctx, "workspace delete: soft delete members failed", zap.Error(err))
			return err
		}
		if err := s.invitations.SoftDeleteByWorkspace(ctx, workspaceID); err != nil {
			logger.Error(ctx, "workspace delete: soft delete invitations failed", zap.Error(err))
			return err
		}
		return nil
	})
	if err != nil {
		logger.Error(ctx, "workspace delete tx failed", zap.String("workspace_id", workspaceID.String()), zap.Error(err))
		return err
	}
	return nil
}
