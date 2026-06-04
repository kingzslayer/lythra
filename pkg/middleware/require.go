package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"lythra.ai/pkg/http/httperr"
	"lythra.ai/pkg/http/httpx"
	"lythra.ai/pkg/scope"
)

const (
	headerUserID      = "X-User-ID"
	headerWorkspaceID = "X-Workspace-ID"
)

var (
	ErrMissingUserHeader = httperr.New("Missing X-User-ID header", http.StatusUnauthorized)
	ErrInvalidUserID     = httperr.New("Invalid user ID", http.StatusUnauthorized)

	ErrMissingWorkspaceHeader = httperr.New("Missing X-Workspace-ID header", http.StatusBadRequest)
	ErrInvalidWorkspaceID     = httperr.New("Invalid workspace ID", http.StatusBadRequest)
)

func RequireUser() gin.HandlerFunc {
	return func(c *gin.Context) {
		raw := c.GetHeader(headerUserID)
		if raw == "" {
			httpx.Error(c, ErrMissingUserHeader)
			return
		}
		uid, err := uuid.Parse(raw)
		if err != nil {
			httpx.Error(c, ErrInvalidUserID.Wrap(err))
			return
		}
		c.Request = c.Request.WithContext(scope.WithUser(c.Request.Context(), uid))

		c.Next()
	}
}

func RequireWorkspaceHeader() gin.HandlerFunc {
	return func(c *gin.Context) {
		raw := c.GetHeader(headerWorkspaceID)
		if raw == "" {
			httpx.Error(c, ErrMissingWorkspaceHeader)
			return
		}
		wid, err := uuid.Parse(raw)
		if err != nil {
			httpx.Error(c, ErrInvalidWorkspaceID.Wrap(err))
			return
		}
		c.Request = c.Request.WithContext(scope.WithWorkspace(c.Request.Context(), wid))

		c.Next()
	}
}
