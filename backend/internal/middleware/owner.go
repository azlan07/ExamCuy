package middleware

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
)

// Owns keeps teachers inside their own rows; admins pass. A missing owner means shared.
// table is a constant from the route table, never user input.
func Owns(db *pgxpool.Pool, table string) echo.MiddlewareFunc {
	query := "SELECT EXISTS(SELECT 1 FROM " + table + " WHERE id::text = $1 AND created_by <> $2)"
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			if c.Get("role") == "teacher" {
				var foreign bool
				if err := db.QueryRow(c.Request().Context(), query, c.Param("id"), c.Get("user_id")).Scan(&foreign); err != nil {
					return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
				}
				if foreign {
					return echo.NewHTTPError(http.StatusNotFound, "data tidak ditemukan")
				}
			}
			return next(c)
		}
	}
}
