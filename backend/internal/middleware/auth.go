package middleware

import (
	"net/http"
	"strings"

	"exam-backend/internal/auth"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
)

// JWTAuth accepts access tokens only, and re-reads role and revocation state so a
// deactivated or demoted user loses access immediately.
func JWTAuth(jwtManager *auth.JWTManager, db *pgxpool.Pool) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			tokenStr := ""
			if parts := strings.SplitN(c.Request().Header.Get("Authorization"), " ", 2); len(parts) == 2 && strings.EqualFold(parts[0], "bearer") {
				tokenStr = parts[1]
			}
			// Browser WebSockets cannot set headers; nowhere else may use the URL.
			if tokenStr == "" && c.Path() == "/api/v1/ws" {
				tokenStr = c.QueryParam("token")
			}
			if tokenStr == "" {
				return echo.NewHTTPError(http.StatusUnauthorized, "missing authorization token")
			}

			claims, err := jwtManager.ValidateType(tokenStr, auth.Access)
			if err != nil {
				return echo.NewHTTPError(http.StatusUnauthorized, "invalid or expired token")
			}

			var role, email string
			var active bool
			var version int
			err = db.QueryRow(c.Request().Context(), "SELECT role, email, is_active, token_version FROM users WHERE id = $1", claims.UserID).Scan(&role, &email, &active, &version)
			if err != nil || !active || version != claims.Version {
				return echo.NewHTTPError(http.StatusUnauthorized, "sesi tidak berlaku, silakan login ulang")
			}

			c.Set("user_id", claims.UserID)
			c.Set("role", role)
			c.Set("email", email)

			return next(c)
		}
	}
}

func RoleAuth(allowedRoles ...string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			role, _ := c.Get("role").(string)
			for _, allowed := range allowedRoles {
				if role == allowed {
					return next(c)
				}
			}
			return echo.NewHTTPError(http.StatusForbidden, "insufficient role")
		}
	}
}
