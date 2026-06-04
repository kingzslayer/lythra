package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"lythra.ai/pkg/http/httperr"
	"lythra.ai/pkg/http/httpx"
	"lythra.ai/pkg/scope"
)

var ErrInsufficientRole = httperr.New("Insufficient permissions", http.StatusForbidden)

func RequireRole(allowed ...string) gin.HandlerFunc {
	allowedSet := make(map[string]struct{}, len(allowed))
	for _, r := range allowed {
		allowedSet[r] = struct{}{}
	}
	return func(c *gin.Context) {
		role, ok := scope.Role(c.Request.Context())
		if !ok {
			httpx.Error(c, ErrInsufficientRole)
			return
		}
		if _, ok := allowedSet[role]; !ok {
			httpx.Error(c, ErrInsufficientRole)
			return
		}
		c.Next()
	}
}
