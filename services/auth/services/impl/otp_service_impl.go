package impl

import (
	"context"
	"crypto/subtle"
	"errors"
	"time"

	goredis "github.com/redis/go-redis/v9"
	"go.uber.org/zap"

	"lythra.ai/pkg/clients/redis"
	"lythra.ai/pkg/clients/resend"
	"lythra.ai/pkg/http/httperr"
	"lythra.ai/pkg/logger"
	"lythra.ai/pkg/utils"
	"lythra.ai/services/auth/config"
	"lythra.ai/services/auth/constants"
	"lythra.ai/services/auth/errs"
	"lythra.ai/services/auth/models/db/postgres"
	"lythra.ai/services/auth/models/dto"
	"lythra.ai/services/auth/models/enum"
	"lythra.ai/services/auth/notifications"
	"lythra.ai/services/auth/repositories"
	"lythra.ai/services/auth/services"
)

type OtpServiceImpl struct {
	users    repositories.UserRepository
	sessions services.SessionService
	rdb      *redis.Client
	mail     *resend.Client
	notifier *notifications.Renderer
	cfg      *config.OtpConfig
}

func NewOtpServiceImpl(users repositories.UserRepository, sessions services.SessionService, rdb *redis.Client, mail *resend.Client, notifier *notifications.Renderer, cfg *config.OtpConfig) services.OtpService {
	return &OtpServiceImpl{users: users, sessions: sessions, rdb: rdb, mail: mail, notifier: notifier, cfg: cfg}
}

func (s *OtpServiceImpl) Request(ctx context.Context, email, ip string) error {
	email = utils.Normalize(email)

	ipRateKey := constants.OtpIPRateKeyPrefix + ip
	ipCount, err := s.rdb.Incr(ctx, ipRateKey).Result()
	if err != nil {
		logger.Error(ctx, "otp request: ip rate counter failed", zap.String("ip", ip), zap.Error(err))
		return httperr.From(err)
	}
	if ipCount == 1 {
		s.rdb.SafeExpire(ctx, ipRateKey, time.Hour)
	}
	if ipCount > int64(s.cfg.MaxPerHourPerIP()) {
		logger.Warn(ctx, "otp request: ip rate limited", zap.String("ip", ip))
		return errs.OtpRateLimited
	}

	if _, err := s.users.GetByEmail(ctx, email); err != nil && !errors.Is(err, errs.UserNotFound) {
		logger.Error(ctx, "otp request: user lookup failed", zap.String("email", email), zap.Error(err))
		return httperr.From(err)
	}

	rateKey := constants.OtpRateKeyPrefix + email
	count, err := s.rdb.Incr(ctx, rateKey).Result()
	if err != nil {
		logger.Error(ctx, "otp request: rate counter failed", zap.String("email", email), zap.Error(err))
		return httperr.From(err)
	}
	if count == 1 {
		s.rdb.SafeExpire(ctx, rateKey, time.Hour)
	}
	if count > int64(s.cfg.MaxPerHour()) {
		logger.Warn(ctx, "otp request: rate limited", zap.String("email", email))
		return errs.OtpRateLimited
	}

	code, err := utils.NumericCode(s.cfg.Digits())
	if err != nil {
		logger.Error(ctx, "otp request: code generation failed", zap.String("email", email), zap.Error(err))
		return httperr.From(err)
	}

	ttl := time.Duration(s.cfg.TTLSeconds()) * time.Second
	codeKey := constants.OtpKeyPrefix + email
	if err := s.rdb.Set(ctx, codeKey, code, ttl).Err(); err != nil {
		logger.Error(ctx, "otp request: code store failed", zap.String("email", email), zap.Error(err))
		return httperr.From(err)
	}
	s.rdb.SafeDel(ctx, constants.OtpAttemptPrefix+email)

	subject := "Your Lythra verification code"
	html, err := s.notifier.OTP(dto.OtpEmailData{Code: code, ExpiryMinutes: s.cfg.TTLSeconds() / 60})
	if err != nil {
		s.rdb.SafeDel(ctx, codeKey)
		if _, derr := s.rdb.Decr(ctx, rateKey).Result(); derr != nil {
			logger.Warn(ctx, "otp request: rate decrement after render fail", zap.String("email", email), zap.Error(derr))
		}
		logger.Error(ctx, "otp request: email render failed", zap.String("email", email), zap.Error(err))
		return httperr.From(err)
	}
	if err := s.mail.Send(ctx, email, subject, html); err != nil {
		s.rdb.SafeDel(ctx, codeKey)
		if _, derr := s.rdb.Decr(ctx, rateKey).Result(); derr != nil {
			logger.Warn(ctx, "otp request: rate decrement after send fail", zap.String("email", email), zap.Error(derr))
		}
		logger.Error(ctx, "otp request: email send failed", zap.String("email", email), zap.Error(err))
		return errs.EmailSendFailed
	}

	return nil
}

func (s *OtpServiceImpl) Verify(ctx context.Context, email, code, name string) (string, error) {
	email = utils.Normalize(email)
	attemptKey := constants.OtpAttemptPrefix + email
	attempts, err := s.rdb.Incr(ctx, attemptKey).Result()
	if err != nil {
		logger.Error(ctx, "otp verify: attempt counter failed", zap.String("email", email), zap.Error(err))
		return "", httperr.From(err)
	}
	if attempts == 1 {
		s.rdb.SafeExpire(ctx, attemptKey, time.Duration(s.cfg.TTLSeconds())*time.Second)
	}
	if attempts > int64(s.cfg.MaxAttempts()) {
		s.rdb.SafeDel(ctx, constants.OtpKeyPrefix+email)
		logger.Warn(ctx, "otp verify: attempts exceeded", zap.String("email", email))
		return "", errs.TooManyAttempts
	}

	codeKey := constants.OtpKeyPrefix + email
	stored, err := s.rdb.GetDel(ctx, codeKey).Result()
	if errors.Is(err, goredis.Nil) {
		logger.Warn(ctx, "otp verify: code expired or absent", zap.String("email", email))
		return "", errs.ExpiredCode
	}
	if err != nil {
		logger.Error(ctx, "otp verify: code lookup failed", zap.String("email", email), zap.Error(err))
		return "", httperr.From(err)
	}
	if subtle.ConstantTimeCompare([]byte(stored), []byte(code)) != 1 {
		s.rdb.SafeSet(ctx, codeKey, stored, time.Duration(s.cfg.TTLSeconds())*time.Second)
		logger.Warn(ctx, "otp verify: code mismatch", zap.String("email", email))
		return "", errs.InvalidCode
	}

	s.rdb.SafeDel(ctx, attemptKey)

	user, err := s.users.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, errs.UserNotFound) {
			if name == "" {
				logger.Warn(ctx, "otp verify: name required for new user", zap.String("email", email))
				return "", errs.NameRequired
			}
			user = &postgres.User{Email: email, Name: name, Status: enum.UserActive}
			if cErr := s.users.Create(ctx, user); cErr != nil {
				logger.Error(ctx, "otp verify: user create failed", zap.String("email", email), zap.Error(cErr))
				return "", httperr.From(cErr)
			}
		} else {
			logger.Error(ctx, "otp verify: user lookup failed", zap.String("email", email), zap.Error(err))
			return "", httperr.From(err)
		}
	}

	token, err := s.sessions.Issue(ctx, user.ID.String())
	if err != nil {
		logger.Error(ctx, "otp verify: session issue failed", zap.String("email", email), zap.Error(err))
		return "", httperr.From(err)
	}

	return token, nil
}
