package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/ArminDashti/lexmora-api/internal/domain"
	"github.com/ArminDashti/lexmora-api/internal/service"
)

func JWTAuth(authService *service.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		auth := c.GetHeader("Authorization")
		if !strings.HasPrefix(auth, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, domain.APIError{
				Error: "missing or invalid authorization header",
				Code:  "UNAUTHORIZED",
			})
			return
		}

		token := strings.TrimPrefix(auth, "Bearer ")
		claims, err := authService.ValidateToken(token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, domain.APIError{
				Error: "invalid or expired token",
				Code:  "UNAUTHORIZED",
			})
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
func RequireAdmin(authService *service.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, err := authService.CurrentUser(c.Request.Context(), c.GetString("user_id"))
		if err != nil {
			c.AbortWithStatusJSON(http.StatusForbidden, domain.APIError{
				Error: "admin access required",
				Code:  "FORBIDDEN",
			})
			return
		}
		if !user.IsActive || user.Role != domain.RoleAdmin {
			c.AbortWithStatusJSON(http.StatusForbidden, domain.APIError{
				Error: "admin access required",
				Code:  "FORBIDDEN",
			})
			return
		}
		c.Set("username", user.Username)
		c.Set("email", user.Email)
		c.Set("role", user.Role)
		c.Next()
	}
}
