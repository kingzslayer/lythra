package main

import (
	"context"
	"os"

	"github.com/gin-gonic/gin"
	"go.uber.org/dig"
	"go.uber.org/zap"

	"lythra.ai/pkg/clients/redis"
	"lythra.ai/pkg/health"
	"lythra.ai/pkg/logger"
	"lythra.ai/pkg/middleware"
	"lythra.ai/pkg/server"
	"lythra.ai/services/auth/config"
	"lythra.ai/services/auth/controllers"
	"lythra.ai/services/auth/injection"
	authmiddleware "lythra.ai/services/auth/middleware"
	"lythra.ai/services/auth/models/enum"
	"lythra.ai/services/auth/repositories"
	"lythra.ai/services/auth/utils"
)

func main() {
	lg, _ := logger.NewLogger(logger.Config{})
	defer lg.Sync()

	container, err := injection.NewServerContainer(lg)
	if err != nil {
		lg.Error("startup failed", zap.String("cause", dig.RootCause(err).Error()))
		_ = lg.Sync()
		os.Exit(1)
	}

	if err := container.Invoke(run); err != nil {
		lg.Error("startup failed", zap.String("cause", dig.RootCause(err).Error()))
		_ = lg.Sync()
		os.Exit(1)
	}
}

func run(
	e *gin.Engine,
	s *server.Server,
	rdb *redis.Client,
	h *health.Controller,
	ac *controllers.AuthController,
	wc *controllers.WorkspaceController,
	mc *controllers.MemberController,
	ic *controllers.InviteController,
	users repositories.UserRepository,
	workspaces repositories.WorkspaceRepository,
	members repositories.WorkspaceMemberRepository,
	sessionCfg *config.SessionConfig,
) error {
	e.GET("/health", h.Health)

	publicAuth := e.Group("/auth")
	{
		publicAuth.POST("/otp/request", ac.RequestOtp)
		publicAuth.POST("/otp/verify", ac.VerifyOtp)
		publicAuth.GET("/google", ac.GoogleRedirect)
		publicAuth.GET("/google/callback", ac.GoogleCallback)
	}

	guardedAuth := e.Group("/auth")
	guardedAuth.Use(
		middleware.Session(rdb, utils.SessionOptions(sessionCfg)),
		authmiddleware.UserStatus(rdb, users),
	)
	{
		guardedAuth.GET("/me", ac.Me)
		guardedAuth.PATCH("/profile", ac.UpdateProfile)
		guardedAuth.POST("/logout", ac.Logout)
	}

	inviteUser := e.Group("/workspace/invite")
	inviteUser.Use(
		middleware.Session(rdb, utils.SessionOptions(sessionCfg)),
		authmiddleware.UserStatus(rdb, users),
	)
	{
		inviteUser.GET("", ic.ListMine)
		inviteUser.POST("", ic.Respond)
	}

	workspaceUserScoped := e.Group("/workspace")
	workspaceUserScoped.Use(
		middleware.Session(rdb, utils.SessionOptions(sessionCfg)),
		authmiddleware.UserStatus(rdb, users),
	)
	{
		workspaceUserScoped.GET("", wc.List)
		workspaceUserScoped.POST("", wc.Create)
		workspaceUserScoped.GET("/:id",
			authmiddleware.WorkspaceMembershipForParam("id", rdb, members, workspaces),
			wc.Get,
		)
	}

	workspaceScoped := e.Group("/workspace")
	workspaceScoped.Use(
		middleware.Session(rdb, utils.SessionOptions(sessionCfg)),
		authmiddleware.UserStatus(rdb, users),
		middleware.RequireWorkspaceHeader(),
		authmiddleware.WorkspaceMembership(rdb, members, workspaces),
	)
	{
		workspaceScoped.PATCH("", middleware.RequireRole(string(enum.RoleOwner)), wc.Update)
		workspaceScoped.DELETE("", middleware.RequireRole(string(enum.RoleOwner)), wc.Delete)
		workspaceScoped.POST("/invite/send",
			middleware.RequireRole(string(enum.RoleOwner), string(enum.RoleAdmin)),
			ic.Send,
		)
		workspaceScoped.GET("/member", mc.List)
		workspaceScoped.PATCH("/member/:user_id",
			middleware.RequireRole(string(enum.RoleOwner), string(enum.RoleAdmin)),
			mc.ChangeRole,
		)
		workspaceScoped.DELETE("/member/:user_id", mc.Remove)
	}

	return s.Run(context.Background())
}
