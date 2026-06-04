package impl

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"golang.org/x/oauth2"
	googleoauth "golang.org/x/oauth2/google"
	"google.golang.org/api/idtoken"

	"lythra.ai/pkg/clients/redis"
	"lythra.ai/pkg/http/httperr"
	"lythra.ai/pkg/logger"
	"lythra.ai/pkg/utils"
	"lythra.ai/services/auth/config"
	"lythra.ai/services/auth/constants"
	"lythra.ai/services/auth/errs"
	"lythra.ai/services/auth/models/db/postgres"
	"lythra.ai/services/auth/models/enum"
	"lythra.ai/services/auth/repositories"
	"lythra.ai/services/auth/services"
)

type GoogleServiceImpl struct {
	users    repositories.UserRepository
	sessions services.SessionService
	rdb      *redis.Client
	oauth    *oauth2.Config
}

func NewGoogleServiceImpl(users repositories.UserRepository, sessions services.SessionService, rdb *redis.Client, cfg *config.OAuthConfig) (services.GoogleService, error) {
	if cfg.ClientID() == "" || cfg.ClientSecret() == "" || cfg.RedirectURL() == "" {
		return nil, errors.New("google oauth client id, secret and redirect url are required")
	}
	return &GoogleServiceImpl{
		users:    users,
		sessions: sessions,
		rdb:      rdb,
		oauth: &oauth2.Config{
			ClientID:     cfg.ClientID(),
			ClientSecret: cfg.ClientSecret(),
			RedirectURL:  cfg.RedirectURL(),
			Scopes:       cfg.Scopes(),
			Endpoint:     googleoauth.Endpoint,
		},
	}, nil
}

func (s *GoogleServiceImpl) AuthURL(ctx context.Context) (string, error) {
	state := uuid.NewString()
	ttl := time.Duration(constants.OAuthStateTTLSeconds) * time.Second
	if err := s.rdb.Set(ctx, constants.OAuthStateKeyPrefix+state, "1", ttl).Err(); err != nil {
		logger.Error(ctx, "google auth url: state store failed", zap.Error(err))
		return "", httperr.From(err)
	}
	return s.oauth.AuthCodeURL(state, oauth2.AccessTypeOffline), nil
}

func (s *GoogleServiceImpl) Exchange(ctx context.Context, state, code string) (string, error) {
	deleted, err := s.rdb.Del(ctx, constants.OAuthStateKeyPrefix+state).Result()
	if err != nil {
		logger.Error(ctx, "google exchange: state lookup failed", zap.Error(err))
		return "", httperr.From(err)
	}
	if deleted == 0 {
		logger.Warn(ctx, "google exchange: invalid or expired state")
		return "", errs.GoogleSignInFailed
	}

	tok, err := s.oauth.Exchange(ctx, code)
	if err != nil {
		logger.Error(ctx, "google exchange: token exchange failed", zap.Error(err))
		return "", errs.GoogleSignInFailed
	}

	idTokenStr, _ := tok.Extra("id_token").(string)
	if idTokenStr == "" {
		logger.Warn(ctx, "google exchange: id_token missing from token response")
		return "", errs.GoogleIdTokenInvalid
	}

	payload, err := idtoken.Validate(ctx, idTokenStr, s.oauth.ClientID)
	if err != nil {
		logger.Error(ctx, "google exchange: id_token validation failed", zap.Error(err))
		return "", errs.GoogleIdTokenInvalid
	}

	emailClaim, _ := payload.Claims["email"].(string)
	nameClaim, _ := payload.Claims["name"].(string)
	verifiedClaim, _ := payload.Claims["email_verified"].(bool)

	email := utils.Normalize(emailClaim)
	if email == "" {
		logger.Warn(ctx, "google exchange: empty email in id_token")
		return "", errs.GoogleSignInFailed
	}
	if !verifiedClaim {
		logger.Warn(ctx, "google exchange: unverified email", zap.String("email", email))
		return "", errs.GoogleSignInFailed
	}

	user, err := s.users.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, errs.UserNotFound) {
			user = &postgres.User{Email: email, Name: nameClaim, Status: enum.UserActive}
			if cErr := s.users.Create(ctx, user); cErr != nil {
				logger.Error(ctx, "google exchange: user create failed", zap.String("email", email), zap.Error(cErr))
				return "", httperr.From(cErr)
			}
		} else {
			logger.Error(ctx, "google exchange: user lookup failed", zap.String("email", email), zap.Error(err))
			return "", httperr.From(err)
		}
	} else if user.Name == "" && nameClaim != "" {
		user.Name = nameClaim
		if uErr := s.users.Update(ctx, user); uErr != nil {
			logger.Error(ctx, "google exchange: user update failed", zap.String("email", email), zap.Error(uErr))
			return "", httperr.From(uErr)
		}
	}

	token, err := s.sessions.Issue(ctx, user.ID.String())
	if err != nil {
		logger.Error(ctx, "google exchange: session issue failed", zap.String("email", email), zap.Error(err))
		return "", httperr.From(err)
	}

	return token, nil
}
