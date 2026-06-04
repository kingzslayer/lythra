package middleware

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"lythra.ai/pkg/clients/redis"
	"lythra.ai/pkg/http/httperr"
	"lythra.ai/pkg/http/httpx"
	gmiddleware "lythra.ai/pkg/middleware"
	"lythra.ai/pkg/scope"
	"lythra.ai/services/auth/constants"
	"lythra.ai/services/auth/errs"
	"lythra.ai/services/auth/models/enum"
	"lythra.ai/services/auth/repositories"
)

func WorkspaceMembership(rdb *redis.Client, members repositories.WorkspaceMemberRepository, workspaces repositories.WorkspaceRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()
		userID, ok := scope.User(ctx)
		if !ok {
			httpx.Error(c, gmiddleware.ErrSessionInvalid)
			return
		}
		workspaceID, ok := scope.Workspace(ctx)
		if !ok {
			httpx.Error(c, gmiddleware.ErrMissingWorkspaceHeader)
			return
		}

		memberCacheKey := constants.WorkspaceMemberCacheKeyPrefix + workspaceID.String() + ":" + userID.String()
		var role enum.Role
		cachedRole, memberCacheErr := rdb.Get(ctx, memberCacheKey).Result()
		if memberCacheErr == nil {
			role = enum.Role(cachedRole)
		} else {
			m, err := members.GetByWorkspaceAndUser(ctx, workspaceID, userID)
			if err != nil {
				if errors.Is(err, errs.MemberNotFound) {
					rdb.SafeSet(ctx, memberCacheKey, "", time.Duration(constants.WorkspaceMemberNegativeCacheTTLSeconds)*time.Second)
					httpx.Error(c, errs.NotAMember)
					return
				}
				httpx.Error(c, httperr.From(err))
				return
			}
			role = m.Role
			rdb.SafeSet(ctx, memberCacheKey, string(role), time.Duration(constants.WorkspaceMemberCacheTTLSeconds)*time.Second)
		}
		if role == "" {
			httpx.Error(c, errs.NotAMember)
			return
		}

		statusCacheKey := constants.WorkspaceStatusCacheKeyPrefix + workspaceID.String()
		var status enum.WorkspaceStatus
		cachedStatus, statusCacheErr := rdb.Get(ctx, statusCacheKey).Result()
		if statusCacheErr == nil {
			status = enum.WorkspaceStatus(cachedStatus)
		} else {
			w, err := workspaces.GetByID(ctx, workspaceID)
			if err != nil {
				httpx.Error(c, httperr.From(err))
				return
			}
			status = w.Status
			rdb.SafeSet(ctx, statusCacheKey, string(status), time.Duration(constants.WorkspaceStatusCacheTTLSeconds)*time.Second)
		}

		switch status {
		case enum.WorkspaceActive:
		case enum.WorkspaceArchived:
			if c.Request.Method != http.MethodGet {
				httpx.Error(c, errs.WorkspaceArchived)
				return
			}
		case enum.WorkspaceSuspended:
			httpx.Error(c, errs.WorkspaceSuspended)
			return
		default:
			httpx.Error(c, errs.WorkspaceSuspended)
			return
		}

		c.Request = c.Request.WithContext(scope.WithRole(ctx, string(role)))
		c.Next()
	}
}

func WorkspaceMembershipForParam(paramName string, rdb *redis.Client, members repositories.WorkspaceMemberRepository, workspaces repositories.WorkspaceRepository) gin.HandlerFunc {
	next := WorkspaceMembership(rdb, members, workspaces)
	return func(c *gin.Context) {
		raw := c.Param(paramName)
		workspaceID, err := uuid.Parse(raw)
		if err != nil {
			httpx.Error(c, gmiddleware.ErrInvalidWorkspaceID.Wrap(err))
			return
		}
		c.Request = c.Request.WithContext(scope.WithWorkspace(c.Request.Context(), workspaceID))
		next(c)
	}
}
