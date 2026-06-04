package impl

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"lythra.ai/pkg/clients/redis"
	"lythra.ai/pkg/clients/resend"
	"lythra.ai/pkg/config"
	"lythra.ai/pkg/http/httperr"
	"lythra.ai/pkg/logger"
	"lythra.ai/pkg/orm"
	"lythra.ai/pkg/utils"
	authconfig "lythra.ai/services/auth/config"
	"lythra.ai/services/auth/constants"
	"lythra.ai/services/auth/errs"
	"lythra.ai/services/auth/models/db/postgres"
	"lythra.ai/services/auth/models/dto"
	"lythra.ai/services/auth/models/enum"
	"lythra.ai/services/auth/models/mappers"
	"lythra.ai/services/auth/notifications"
	"lythra.ai/services/auth/repositories"
	"lythra.ai/services/auth/services"
)

type InviteServiceImpl struct {
	txMgr       *orm.TxManager
	rdb         *redis.Client
	users       repositories.UserRepository
	workspaces  repositories.WorkspaceRepository
	members     repositories.WorkspaceMemberRepository
	invitations repositories.WorkspaceInvitationRepository
	mail        *resend.Client
	notifier    *notifications.Renderer
	cfg         *authconfig.InvitationConfig
	web         *config.WebConfig
}

func NewInviteServiceImpl(
	txMgr *orm.TxManager,
	rdb *redis.Client,
	users repositories.UserRepository,
	workspaces repositories.WorkspaceRepository,
	members repositories.WorkspaceMemberRepository,
	invitations repositories.WorkspaceInvitationRepository,
	mail *resend.Client,
	notifier *notifications.Renderer,
	cfg *authconfig.InvitationConfig,
	web *config.WebConfig,
) services.InviteService {
	return &InviteServiceImpl{
		txMgr:       txMgr,
		rdb:         rdb,
		users:       users,
		workspaces:  workspaces,
		members:     members,
		invitations: invitations,
		mail:        mail,
		notifier:    notifier,
		cfg:         cfg,
		web:         web,
	}
}

func (s *InviteServiceImpl) Send(ctx context.Context, actorID, workspaceID uuid.UUID, in dto.SendInviteRequest) error {
	if in.Role != enum.RoleOwner && in.Role != enum.RoleAdmin && in.Role != enum.RoleMember {
		logger.Warn(ctx, "invalid invite role", zap.String("role", string(in.Role)))
		return errs.InsufficientRole
	}
	actor, err := s.members.GetByWorkspaceAndUser(ctx, workspaceID, actorID)
	if err != nil {
		logger.Error(ctx, "invite send: load actor failed", zap.String("workspace_id", workspaceID.String()), zap.String("actor_id", actorID.String()), zap.Error(err))
		return err
	}
	if in.Role == enum.RoleOwner && actor.Role != enum.RoleOwner {
		logger.Warn(ctx, "non-owner attempted to invite as owner", zap.String("actor_id", actorID.String()))
		return errs.AdminCannotPromoteToOwner
	}

	email := utils.Normalize(in.Email)

	existingUser, err := s.users.GetByEmail(ctx, email)
	if err != nil && !errors.Is(err, errs.UserNotFound) {
		logger.Error(ctx, "invite send: load existing user failed", zap.String("email", email), zap.Error(err))
		return err
	}
	if existingUser != nil {
		m, err := s.members.GetByWorkspaceAndUser(ctx, workspaceID, existingUser.ID)
		if err != nil && !errors.Is(err, errs.MemberNotFound) {
			logger.Error(ctx, "invite send: load existing member failed", zap.String("workspace_id", workspaceID.String()), zap.String("user_id", existingUser.ID.String()), zap.Error(err))
			return err
		}
		if m != nil {
			logger.Info(ctx, "invite send: target already a member, no-op", zap.String("workspace_id", workspaceID.String()), zap.String("user_id", existingUser.ID.String()))
			return nil
		}
	}

	existingInvite, err := s.invitations.GetPendingByWorkspaceAndEmail(ctx, workspaceID, email)
	if err != nil && !errors.Is(err, errs.InviteNotFound) {
		logger.Error(ctx, "invite send: load existing pending invite failed", zap.String("workspace_id", workspaceID.String()), zap.String("email", email), zap.Error(err))
		return err
	}
	if existingInvite != nil {
		logger.Info(ctx, "invite send: pending invite already exists, no-op", zap.String("workspace_id", workspaceID.String()), zap.String("email", email))
		return nil
	}

	day := time.Now().UTC().Format("20060102")
	rateKey := constants.InviteRateKeyPrefix + workspaceID.String() + ":" + day
	count, err := s.rdb.Incr(ctx, rateKey).Result()
	if err != nil {
		logger.Error(ctx, "invite rate limit incr failed", zap.Error(err))
		return httperr.From(err)
	}
	if count == 1 {
		s.rdb.SafeExpire(ctx, rateKey, 26*time.Hour)
	}
	if int(count) > s.cfg.MaxPerWorkspacePerDay() {
		logger.Warn(ctx, "invite rate limited", zap.String("workspace_id", workspaceID.String()))
		return errs.InviteRateLimited
	}

	workspace, err := s.workspaces.GetByID(ctx, workspaceID)
	if err != nil {
		logger.Error(ctx, "invite send: load workspace failed", zap.String("workspace_id", workspaceID.String()), zap.Error(err))
		return err
	}
	inviter, err := s.users.GetByID(ctx, actorID.String())
	if err != nil {
		logger.Error(ctx, "invite send: load inviter failed", zap.String("actor_id", actorID.String()), zap.Error(err))
		return err
	}

	token, err := utils.RandomToken()
	if err != nil {
		logger.Error(ctx, "invite token generation failed", zap.Error(err))
		return httperr.From(err)
	}
	hash := sha256.Sum256([]byte(token))
	tokenHash := hex.EncodeToString(hash[:])

	inv := &postgres.WorkspaceInvitation{
		WorkspaceID: workspaceID,
		Email:       email,
		Role:        in.Role,
		TokenHash:   tokenHash,
		Status:      enum.InvitationPending,
		InvitedBy:   actorID,
		ExpiresAt:   time.Now().Add(s.cfg.TTL()),
	}
	if err := s.invitations.Create(ctx, inv); err != nil {
		logger.Error(ctx, "invite create failed", zap.String("workspace_id", workspaceID.String()), zap.Error(err))
		return err
	}

	acceptURL := s.web.AppBaseURL() + s.cfg.AcceptPath() + "?token=" + url.QueryEscape(token)
	ttlDays := int(s.cfg.TTL() / (24 * time.Hour))
	subject := fmt.Sprintf("You've been invited to %s on Lythra", workspace.Name)
	html, err := s.notifier.Invite(dto.InviteEmailData{
		WorkspaceName: workspace.Name,
		InviterName:   inviter.Name,
		InviterEmail:  inviter.Email,
		Role:          string(in.Role),
		AcceptURL:     acceptURL,
		TTLDays:       ttlDays,
	})
	if err != nil {
		logger.Error(ctx, "invite email render failed; rolling back invitation", zap.String("invite_id", inv.ID.String()), zap.Error(err))
		s.rollbackPendingInvite(ctx, inv.ID, rateKey)
		return httperr.From(err)
	}
	if err := s.mail.Send(ctx, email, subject, html); err != nil {
		logger.Error(ctx, "invite email send failed; rolling back invitation", zap.String("invite_id", inv.ID.String()), zap.Error(err))
		s.rollbackPendingInvite(ctx, inv.ID, rateKey)
		return errs.InviteEmailSendFailed
	}
	return nil
}

func (s *InviteServiceImpl) ListPendingForUser(ctx context.Context, userID uuid.UUID) ([]dto.PendingInviteResponse, error) {
	user, err := s.users.GetByID(ctx, userID.String())
	if err != nil {
		logger.Error(ctx, "list pending invites: load user failed", zap.String("user_id", userID.String()), zap.Error(err))
		return nil, err
	}
	invites, err := s.invitations.ListPendingByEmail(ctx, user.Email, time.Now())
	if err != nil {
		logger.Error(ctx, "list pending invites: load invites failed", zap.String("user_id", userID.String()), zap.Error(err))
		return nil, err
	}
	if len(invites) == 0 {
		logger.Info(ctx, "list pending invites: empty", zap.String("user_id", userID.String()))
		return []dto.PendingInviteResponse{}, nil
	}
	workspaceIDs := make([]uuid.UUID, 0, len(invites))
	inviterIDs := make([]string, 0, len(invites))
	for _, inv := range invites {
		workspaceIDs = append(workspaceIDs, inv.WorkspaceID)
		inviterIDs = append(inviterIDs, inv.InvitedBy.String())
	}
	workspaces, err := s.workspaces.ListByIDs(ctx, workspaceIDs)
	if err != nil {
		logger.Error(ctx, "list pending invites: load workspaces failed", zap.String("user_id", userID.String()), zap.Error(err))
		return nil, err
	}
	workspaceNames := make(map[uuid.UUID]string, len(workspaces))
	for _, w := range workspaces {
		workspaceNames[w.ID] = w.Name
	}
	inviters, err := s.users.ListByIDs(ctx, inviterIDs)
	if err != nil {
		logger.Error(ctx, "list pending invites: load inviters failed", zap.String("user_id", userID.String()), zap.Error(err))
		return nil, err
	}
	inviterNames := make(map[uuid.UUID]string, len(inviters))
	for _, u := range inviters {
		inviterNames[u.ID] = u.Name
	}
	out := make([]dto.PendingInviteResponse, 0, len(invites))
	for i := range invites {
		inv := invites[i]
		out = append(out, mappers.ToPendingInviteResponse(&inv, workspaceNames[inv.WorkspaceID], inviterNames[inv.InvitedBy]))
	}
	return out, nil
}

func (s *InviteServiceImpl) Respond(ctx context.Context, userID uuid.UUID, in dto.RespondInviteRequest) (dto.RespondInviteResponse, error) {
	if in.Action != enum.InvitationActionAccept && in.Action != enum.InvitationActionReject {
		logger.Warn(ctx, "invalid invite action", zap.String("action", string(in.Action)))
		return dto.RespondInviteResponse{}, errs.InvalidInviteAction
	}

	hash := sha256.Sum256([]byte(in.Token))
	tokenHash := hex.EncodeToString(hash[:])
	inv, err := s.invitations.GetByTokenHash(ctx, tokenHash)
	if err != nil {
		logger.Error(ctx, "invite respond: load invite failed", zap.Error(err))
		return dto.RespondInviteResponse{}, err
	}
	inviteID := inv.ID

	user, err := s.users.GetByID(ctx, userID.String())
	if err != nil {
		logger.Error(ctx, "invite respond: load user failed", zap.String("user_id", userID.String()), zap.Error(err))
		return dto.RespondInviteResponse{}, err
	}
	if utils.Normalize(user.Email) != utils.Normalize(inv.Email) {
		logger.Warn(ctx, "invite email mismatch",
			zap.String("user_id", userID.String()),
			zap.String("invite_id", inviteID.String()),
		)
		return dto.RespondInviteResponse{}, errs.InviteNotForYou
	}
	if inv.Status != enum.InvitationPending {
		logger.Warn(ctx, "invite respond: invite not pending", zap.String("invite_id", inviteID.String()), zap.String("status", string(inv.Status)))
		return dto.RespondInviteResponse{}, errs.InviteNotPending
	}
	if time.Now().After(inv.ExpiresAt) {
		logger.Warn(ctx, "invite respond: invite expired", zap.String("invite_id", inviteID.String()))
		return dto.RespondInviteResponse{}, errs.InviteExpired
	}

	now := time.Now()

	if in.Action == enum.InvitationActionReject {
		if err := s.invitations.MarkRejected(ctx, inviteID, now); err != nil {
			logger.Error(ctx, "invite respond: mark rejected failed", zap.String("invite_id", inviteID.String()), zap.Error(err))
			return dto.RespondInviteResponse{}, err
		}
		return dto.RespondInviteResponse{Status: "rejected"}, nil
	}

	existingMember, err := s.members.GetByWorkspaceAndUser(ctx, inv.WorkspaceID, userID)
	if err != nil && !errors.Is(err, errs.MemberNotFound) {
		logger.Error(ctx, "invite accept: load existing member failed", zap.String("workspace_id", inv.WorkspaceID.String()), zap.String("user_id", userID.String()), zap.Error(err))
		return dto.RespondInviteResponse{}, err
	}

	err = s.txMgr.Do(ctx, func(ctx context.Context) error {
		if existingMember == nil {
			member := &postgres.WorkspaceMember{
				WorkspaceID: inv.WorkspaceID,
				UserID:      userID,
				Role:        inv.Role,
			}
			if err := s.members.Create(ctx, member); err != nil {
				logger.Error(ctx, "invite accept: create member failed", zap.String("workspace_id", inv.WorkspaceID.String()), zap.String("user_id", userID.String()), zap.Error(err))
				return err
			}
		} else if existingMember.Role != inv.Role {
			if err := s.members.UpdateRole(ctx, inv.WorkspaceID, userID, inv.Role, userID); err != nil {
				logger.Error(ctx, "invite accept: update role failed", zap.String("workspace_id", inv.WorkspaceID.String()), zap.String("user_id", userID.String()), zap.Error(err))
				return err
			}
		}
		if err := s.invitations.MarkAccepted(ctx, inviteID, userID, now); err != nil {
			logger.Error(ctx, "invite accept: mark accepted failed", zap.String("invite_id", inviteID.String()), zap.Error(err))
			return err
		}
		return nil
	})
	if err != nil {
		logger.Error(ctx, "invite respond: accept tx failed", zap.String("invite_id", inviteID.String()), zap.Error(err))
		return dto.RespondInviteResponse{}, err
	}

	cacheKey := constants.WorkspaceMemberCacheKeyPrefix + inv.WorkspaceID.String() + ":" + userID.String()
	s.rdb.SafeDel(ctx, cacheKey)
	s.rdb.SafeSet(ctx, cacheKey, string(inv.Role), time.Duration(constants.WorkspaceMemberCacheTTLSeconds)*time.Second)

	return dto.RespondInviteResponse{
		Status:      "accepted",
		WorkspaceID: inv.WorkspaceID.String(),
	}, nil
}

func (s *InviteServiceImpl) rollbackPendingInvite(ctx context.Context, inviteID uuid.UUID, rateKey string) {
	if err := s.invitations.SoftDelete(ctx, inviteID); err != nil {
		logger.Warn(ctx, "invite rollback delete failed", zap.String("invite_id", inviteID.String()), zap.Error(err))
	}
	if _, err := s.rdb.Decr(ctx, rateKey).Result(); err != nil {
		logger.Warn(ctx, "invite rollback rate decrement failed", zap.String("invite_id", inviteID.String()), zap.Error(err))
	}
}
