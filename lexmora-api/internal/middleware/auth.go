package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/ArminDashti/lexmora-api/internal/domain"
	"github.com/ArminDashti/lexmora-api/internal/service"
)

// bearerToken extracts the presented credential: Authorization: Bearer …,
// or an X-API-Key header carrying the raw API key.
func bearerToken(c *gin.Context) string {
	if auth := c.GetHeader("Authorization"); strings.HasPrefix(auth, "Bearer ") {
		return strings.TrimSpace(strings.TrimPrefix(auth, "Bearer "))
	}
	return strings.TrimSpace(c.GetHeader("X-API-Key"))
}

func unauthorized(c *gin.Context, message string) {
	c.AbortWithStatusJSON(http.StatusUnauthorized, domain.APIError{
		Error: message,
		Code:  "UNAUTHORIZED",
	})
}

// BearerAuth accepts either a JWT session token or a per-user API key
// (lx_…). API-key callers are flagged with api_key_auth so admin routes
// and key management can refuse them (see RequireAdmin / handlers).
func BearerAuth(authService *service.AuthService, apiKeyService *service.ApiKeyService) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := bearerToken(c)
		if token == "" {
			unauthorized(c, "missing or invalid authorization header")
			return
		}

		if service.IsApiKeyToken(token) {
			user, key, err := apiKeyService.Authenticate(c.Request.Context(), token)
			if err != nil {
				unauthorized(c, "invalid or expired token")
				return
			}
			c.Set("username", user.Username)
			c.Set("user_id", user.ID.String())
			c.Set("email", user.Email)
			c.Set("role", user.Role)
			c.Set("api_key_auth", true)
			c.Set("api_key_id", key.ID.String())
			c.Next()
			return
		}

		claims, err := authService.ValidateToken(token)
		if err != nil {
			unauthorized(c, "invalid or expired token")
			return
		}

		c.Set("username", claims.Username)
		c.Set("user_id", claims.UserID)
		c.Set("email", claims.Email)
		c.Set("role", claims.Role)
		c.Next()
	}
}

// RequireAdmin re-checks the caller's current role/active state in the DB,
// so demoting or deactivating an admin revokes admin access immediately
// (and tokens issued before roles existed still work after promotion).
// API keys are refused outright: a leaked key must never reach admin-only
// surfaces such as settings (provider secrets) or user management.
func RequireAdmin(authService *service.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		forbidden := func() {
			c.AbortWithStatusJSON(http.StatusForbidden, domain.APIError{
				Error: "admin access required",
				Code:  "FORBIDDEN",
			})
		}
		if c.GetBool("api_key_auth") {
			forbidden()
			return
		}
		user, err := authService.CurrentUser(c.Request.Context(), c.GetString("user_id"))
		if err != nil {
			forbidden()
			return
		}
		if !user.IsActive || user.Role != domain.RoleAdmin {
			forbidden()
			return
		}
		c.Set("username", user.Username)
		c.Set("email", user.Email)
		c.Set("role", user.Role)
		c.Next()
	}
}
