package injection

import (
	"go.uber.org/dig"
	"go.uber.org/zap"

	"lythra.ai/pkg/clients/postgres"
	"lythra.ai/pkg/clients/redis"
	"lythra.ai/pkg/clients/resend"
	"lythra.ai/pkg/config"
	"lythra.ai/pkg/health"
	"lythra.ai/pkg/orm"
	"lythra.ai/pkg/registry"
	"lythra.ai/pkg/server"
	serverconfig "lythra.ai/pkg/server/config"
	authconfig "lythra.ai/services/auth/config"
	"lythra.ai/services/auth/controllers"
	"lythra.ai/services/auth/notifications"
	repoimpl "lythra.ai/services/auth/repositories/impl"
	svcimpl "lythra.ai/services/auth/services/impl"
)

func baseContainer(logger *zap.Logger) (*dig.Container, error) {
	c := dig.New()

	if err := c.Provide(func() *zap.Logger { return logger }); err != nil {
		logger.Error("failed to provide logger", zap.Error(err))
		return nil, err
	}
	if err := c.Provide(func() registry.Service { return registry.Auth }); err != nil {
		logger.Error("failed to provide service", zap.Error(err))
		return nil, err
	}
	if err := c.Provide(ProvideDefaultConfig); err != nil {
		logger.Error("failed to provide default config", zap.Error(err))
		return nil, err
	}
	if err := c.Provide(config.NewConfig); err != nil {
		logger.Error("failed to provide config", zap.Error(err))
		return nil, err
	}
	if err := c.Provide(config.NewEnvConfig); err != nil {
		logger.Error("failed to provide env config", zap.Error(err))
		return nil, err
	}
	if err := c.Provide(config.NewWebConfig); err != nil {
		logger.Error("failed to provide web config", zap.Error(err))
		return nil, err
	}
	if err := c.Provide(serverconfig.NewServerConfig); err != nil {
		logger.Error("failed to provide server config", zap.Error(err))
		return nil, err
	}
	if err := c.Provide(serverconfig.NewSecurityConfig); err != nil {
		logger.Error("failed to provide security config", zap.Error(err))
		return nil, err
	}
	if err := c.Provide(serverconfig.NewRateLimitConfig); err != nil {
		logger.Error("failed to provide ratelimit config", zap.Error(err))
		return nil, err
	}
	if err := c.Provide(redis.NewRedisConfig); err != nil {
		logger.Error("failed to provide redis config", zap.Error(err))
		return nil, err
	}
	if err := c.Provide(redis.NewClient); err != nil {
		logger.Error("failed to provide redis client", zap.Error(err))
		return nil, err
	}
	if err := c.Provide(postgres.NewPostgresConfig); err != nil {
		logger.Error("failed to provide postgres config", zap.Error(err))
		return nil, err
	}
	if err := c.Provide(postgres.NewClient); err != nil {
		logger.Error("failed to provide postgres client", zap.Error(err))
		return nil, err
	}
	if err := c.Provide(orm.NewTxManager); err != nil {
		logger.Error("failed to provide tx manager", zap.Error(err))
		return nil, err
	}
	if err := c.Provide(health.NewController); err != nil {
		logger.Error("failed to provide health controller", zap.Error(err))
		return nil, err
	}
	if err := c.Provide(resend.NewResendConfig); err != nil {
		logger.Error("failed to provide resend config", zap.Error(err))
		return nil, err
	}
	if err := c.Provide(resend.NewClient); err != nil {
		logger.Error("failed to provide resend client", zap.Error(err))
		return nil, err
	}
	if err := c.Provide(notifications.NewRenderer); err != nil {
		logger.Error("failed to provide notification renderer", zap.Error(err))
		return nil, err
	}
	if err := c.Provide(authconfig.NewOAuthConfig); err != nil {
		logger.Error("failed to provide oauth config", zap.Error(err))
		return nil, err
	}
	if err := c.Provide(authconfig.NewSessionConfig); err != nil {
		logger.Error("failed to provide session config", zap.Error(err))
		return nil, err
	}
	if err := c.Provide(authconfig.NewOtpConfig); err != nil {
		logger.Error("failed to provide otp config", zap.Error(err))
		return nil, err
	}
	if err := c.Provide(authconfig.NewInvitationConfig); err != nil {
		logger.Error("failed to provide invitation config", zap.Error(err))
		return nil, err
	}
	if err := c.Provide(repoimpl.NewUserRepositoryImpl); err != nil {
		logger.Error("failed to provide user repository", zap.Error(err))
		return nil, err
	}
	if err := c.Provide(repoimpl.NewSessionRepositoryImpl); err != nil {
		logger.Error("failed to provide session repository", zap.Error(err))
		return nil, err
	}
	if err := c.Provide(repoimpl.NewWorkspaceRepositoryImpl); err != nil {
		logger.Error("failed to provide workspace repository", zap.Error(err))
		return nil, err
	}
	if err := c.Provide(repoimpl.NewWorkspaceMemberRepositoryImpl); err != nil {
		logger.Error("failed to provide workspace member repository", zap.Error(err))
		return nil, err
	}
	if err := c.Provide(repoimpl.NewWorkspaceInvitationRepositoryImpl); err != nil {
		logger.Error("failed to provide workspace invitation repository", zap.Error(err))
		return nil, err
	}
	if err := c.Provide(svcimpl.NewSessionServiceImpl); err != nil {
		logger.Error("failed to provide session service", zap.Error(err))
		return nil, err
	}
	if err := c.Provide(svcimpl.NewOtpServiceImpl); err != nil {
		logger.Error("failed to provide otp service", zap.Error(err))
		return nil, err
	}
	if err := c.Provide(svcimpl.NewGoogleServiceImpl); err != nil {
		logger.Error("failed to provide google service", zap.Error(err))
		return nil, err
	}
	if err := c.Provide(svcimpl.NewProfileServiceImpl); err != nil {
		logger.Error("failed to provide profile service", zap.Error(err))
		return nil, err
	}
	if err := c.Provide(svcimpl.NewWorkspaceServiceImpl); err != nil {
		logger.Error("failed to provide workspace service", zap.Error(err))
		return nil, err
	}
	if err := c.Provide(svcimpl.NewWorkspaceMemberServiceImpl); err != nil {
		logger.Error("failed to provide workspace member service", zap.Error(err))
		return nil, err
	}
	if err := c.Provide(svcimpl.NewInviteServiceImpl); err != nil {
		logger.Error("failed to provide invite service", zap.Error(err))
		return nil, err
	}
	if err := c.Provide(controllers.NewAuthController); err != nil {
		logger.Error("failed to provide auth controller", zap.Error(err))
		return nil, err
	}
	if err := c.Provide(controllers.NewWorkspaceController); err != nil {
		logger.Error("failed to provide workspace controller", zap.Error(err))
		return nil, err
	}
	if err := c.Provide(controllers.NewMemberController); err != nil {
		logger.Error("failed to provide member controller", zap.Error(err))
		return nil, err
	}
	if err := c.Provide(controllers.NewInviteController); err != nil {
		logger.Error("failed to provide invite controller", zap.Error(err))
		return nil, err
	}

	return c, nil
}

func NewServerContainer(logger *zap.Logger) (*dig.Container, error) {
	c, err := baseContainer(logger)
	if err != nil {
		return nil, err
	}

	if err := c.Provide(server.NewEngine); err != nil {
		logger.Error("failed to provide engine", zap.Error(err))
		return nil, err
	}
	if err := c.Provide(server.NewServer); err != nil {
		logger.Error("failed to provide server", zap.Error(err))
		return nil, err
	}

	return c, nil
}
