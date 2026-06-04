package impl

import (
	"context"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"lythra.ai/pkg/clients/redis"
	"lythra.ai/pkg/logger"
	"lythra.ai/services/auth/constants"
	"lythra.ai/services/auth/errs"
	"lythra.ai/services/auth/models/dto"
	"lythra.ai/services/auth/models/enum"
	"lythra.ai/services/auth/models/mappers"
	"lythra.ai/services/auth/repositories"
	"lythra.ai/services/auth/services"
)

type WorkspaceMemberServiceImpl struct {
	rdb     *redis.Client
	members repositories.WorkspaceMemberRepository
}

func NewWorkspaceMemberServiceImpl(rdb *redis.Client, members repositories.WorkspaceMemberRepository) services.WorkspaceMemberService {
	return &WorkspaceMemberServiceImpl{rdb: rdb, members: members}
}

func (s *WorkspaceMemberServiceImpl) List(ctx context.Context, workspaceID uuid.UUID) ([]dto.MemberResponse, error) {
	memberRows, err := s.members.ListByWorkspace(ctx, workspaceID)
	if err != nil {
		logger.Error(ctx, "member list: load rows failed", zap.String("workspace_id", workspaceID.String()), zap.Error(err))
		return nil, err
	}
	if len(memberRows) == 0 {
		logger.Info(ctx, "member list: empty", zap.String("workspace_id", workspaceID.String()))
		return []dto.MemberResponse{}, nil
	}
	userIDs := make([]uuid.UUID, 0, len(memberRows))
	for _, m := range memberRows {
		userIDs = append(userIDs, m.UserID)
	}
	users, err := s.members.ListUsersForWorkspace(ctx, workspaceID, userIDs)
	if err != nil {
		logger.Error(ctx, "member list: load users failed", zap.String("workspace_id", workspaceID.String()), zap.Error(err))
		return nil, err
	}
	userByID := make(map[uuid.UUID]int, len(users))
	for i := range users {
		userByID[users[i].ID] = i
	}
	out := make([]dto.MemberResponse, 0, len(memberRows))
	for i := range memberRows {
		m := memberRows[i]
		uIdx, ok := userByID[m.UserID]
		if !ok {
			logger.Warn(ctx, "member list: user not found for member, skipping", zap.String("workspace_id", workspaceID.String()), zap.String("user_id", m.UserID.String()))
			continue
		}
		out = append(out, mappers.ToMemberResponse(&m, &users[uIdx]))
	}
	return out, nil
}

func (s *WorkspaceMemberServiceImpl) ChangeRole(ctx context.Context, actorID, workspaceID, targetUserID uuid.UUID, newRole enum.Role) (enum.Role, error) {
	if actorID == targetUserID {
		logger.Warn(ctx, "self role change attempted", zap.String("user_id", actorID.String()))
		return "", errs.CannotChangeOwnRole
	}
	if newRole != enum.RoleOwner && newRole != enum.RoleAdmin && newRole != enum.RoleMember {
		logger.Warn(ctx, "invalid role", zap.String("role", string(newRole)))
		return "", errs.InsufficientRole
	}
	actor, err := s.members.GetByWorkspaceAndUser(ctx, workspaceID, actorID)
	if err != nil {
		logger.Error(ctx, "change role: load actor failed", zap.String("workspace_id", workspaceID.String()), zap.String("actor_id", actorID.String()), zap.Error(err))
		return "", err
	}
	target, err := s.members.GetByWorkspaceAndUser(ctx, workspaceID, targetUserID)
	if err != nil {
		logger.Error(ctx, "change role: load target failed", zap.String("workspace_id", workspaceID.String()), zap.String("target_user_id", targetUserID.String()), zap.Error(err))
		return "", err
	}
	if actor.Role == enum.RoleMember {
		logger.Warn(ctx, "member cannot change roles", zap.String("actor_id", actorID.String()))
		return "", errs.InsufficientRole
	}
	if actor.Role == enum.RoleAdmin {
		if target.Role == enum.RoleOwner {
			logger.Warn(ctx, "admin cannot affect owner", zap.String("workspace_id", workspaceID.String()))
			return "", errs.AdminCannotAffectOwner
		}
		if newRole == enum.RoleOwner {
			logger.Warn(ctx, "admin cannot promote to owner", zap.String("workspace_id", workspaceID.String()))
			return "", errs.AdminCannotPromoteToOwner
		}
	}
	if target.Role == enum.RoleOwner && newRole != enum.RoleOwner {
		count, err := s.members.CountOwners(ctx, workspaceID)
		if err != nil {
			logger.Error(ctx, "change role: count owners failed", zap.String("workspace_id", workspaceID.String()), zap.Error(err))
			return "", err
		}
		if count <= 1 {
			logger.Warn(ctx, "last owner protected", zap.String("workspace_id", workspaceID.String()))
			return "", errs.LastOwnerProtected
		}
	}
	if newRole == target.Role {
		logger.Info(ctx, "change role: no-op same role", zap.String("workspace_id", workspaceID.String()), zap.String("target_user_id", targetUserID.String()), zap.String("role", string(newRole)))
		return target.Role, nil
	}
	if err := s.members.UpdateRole(ctx, workspaceID, targetUserID, newRole, actorID); err != nil {
		logger.Error(ctx, "change role: update failed", zap.String("workspace_id", workspaceID.String()), zap.String("target_user_id", targetUserID.String()), zap.Error(err))
		return "", err
	}
	s.rdb.SafeDel(ctx, constants.WorkspaceMemberCacheKeyPrefix+workspaceID.String()+":"+targetUserID.String())
	return newRole, nil
}

func (s *WorkspaceMemberServiceImpl) Remove(ctx context.Context, actorID, workspaceID, targetUserID uuid.UUID) error {
	actor, err := s.members.GetByWorkspaceAndUser(ctx, workspaceID, actorID)
	if err != nil {
		logger.Error(ctx, "member remove: load actor failed", zap.String("workspace_id", workspaceID.String()), zap.String("actor_id", actorID.String()), zap.Error(err))
		return err
	}
	target, err := s.members.GetByWorkspaceAndUser(ctx, workspaceID, targetUserID)
	if err != nil {
		logger.Error(ctx, "member remove: load target failed", zap.String("workspace_id", workspaceID.String()), zap.String("target_user_id", targetUserID.String()), zap.Error(err))
		return err
	}
	if actorID == targetUserID {
		if target.Role == enum.RoleOwner {
			count, err := s.members.CountOwners(ctx, workspaceID)
			if err != nil {
				logger.Error(ctx, "member remove: count owners (self) failed", zap.String("workspace_id", workspaceID.String()), zap.Error(err))
				return err
			}
			if count <= 1 {
				logger.Warn(ctx, "last owner cannot leave", zap.String("workspace_id", workspaceID.String()))
				return errs.LastOwnerProtected
			}
		}
	} else {
		if actor.Role == enum.RoleMember {
			logger.Warn(ctx, "member cannot remove others", zap.String("actor_id", actorID.String()))
			return errs.InsufficientRole
		}
		if actor.Role == enum.RoleAdmin && target.Role == enum.RoleOwner {
			logger.Warn(ctx, "admin cannot remove owner", zap.String("workspace_id", workspaceID.String()))
			return errs.AdminCannotAffectOwner
		}
		if target.Role == enum.RoleOwner {
			count, err := s.members.CountOwners(ctx, workspaceID)
			if err != nil {
				logger.Error(ctx, "member remove: count owners failed", zap.String("workspace_id", workspaceID.String()), zap.Error(err))
				return err
			}
			if count <= 1 {
				logger.Warn(ctx, "last owner protected on remove", zap.String("workspace_id", workspaceID.String()))
				return errs.LastOwnerProtected
			}
		}
	}
	if err := s.members.SoftDelete(ctx, workspaceID, targetUserID); err != nil {
		logger.Error(ctx, "member remove: soft delete failed", zap.String("workspace_id", workspaceID.String()), zap.String("target_user_id", targetUserID.String()), zap.Error(err))
		return err
	}
	s.rdb.SafeDel(ctx, constants.WorkspaceMemberCacheKeyPrefix+workspaceID.String()+":"+targetUserID.String())
	return nil
}
