package middleware

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/TristanJacobFr/DroplyBackend/internal/identity"
	"github.com/gin-gonic/gin"
)

type SessionResolver interface {
	AccountBySession(context.Context, string) (identity.Account, error)
}

const principalKey = "droply.principal"

func Principal(c *gin.Context) (identity.Account, bool) {
	value, exists := c.Get(principalKey)
	if !exists {
		return identity.Account{}, false
	}
	account, ok := value.(identity.Account)
	return account, ok
}

func OptionalAuth(resolver SessionResolver) gin.HandlerFunc {
	return authenticate(resolver, false)
}

func RequireAuth(resolver SessionResolver) gin.HandlerFunc {
	return authenticate(resolver, true)
}

func authenticate(resolver SessionResolver, required bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		token, _ := c.Cookie("session")
		if token != "" {
			account, err := resolver.AccountBySession(c.Request.Context(), token)
			switch {
			case err == nil:
				c.Set(principalKey, account)
			case errors.Is(err, identity.ErrInvalidSession):
			default:
				slog.ErrorContext(c.Request.Context(), "session lookup failed", "error", err)
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Unable to verify session", "code": "INTERNAL_ERROR"})
				return
			}
		}
		if _, ok := Principal(c); required && !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Not authenticated", "code": "AUTH_REQUIRED"})
			return
		}
		c.Next()
	}
}

// RequireAdmin runs after RequireAuth so permissions are resolved from the
// current persisted role on every request.
func RequireAdmin(c *gin.Context) {
	account, ok := Principal(c)
	if !ok {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Not authenticated", "code": "AUTH_REQUIRED"})
		return
	}
	if !account.IsAdmin() {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Administrator access required", "code": "FORBIDDEN"})
		return
	}
	c.Next()
}
