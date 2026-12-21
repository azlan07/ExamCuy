package handler

import (
	"fmt"
	"net/http"

	"github.com/labstack/echo/v4"
	"golang.org/x/crypto/bcrypt"
)

const maxImport = 500

// POST /api/v1/users/import creates student accounts in bulk. Bad rows are reported, not fatal.
func (h *UserHandler) Import(c echo.Context) error {
	var req struct {
		Users []CreateUserReq `json:"users"`
	}
	if err := c.Bind(&req); err != nil || len(req.Users) == 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "daftar siswa kosong")
	}
	if len(req.Users) > maxImport {
		return echo.NewHTTPError(http.StatusBadRequest, fmt.Sprintf("maksimal %d siswa per impor", maxImport))
	}

	ctx := c.Request().Context()
	created := 0
	failed := []map[string]any{}
	for i, u := range req.Users {
		reject := func(reason string) {
			failed = append(failed, map[string]any{"row": i + 1, "email": u.Email, "reason": reason})
		}
		role := "student"
		if err := validateUser(&u.Email, &u.Name, &role); err != nil {
			reject(fmt.Sprint(err.(*echo.HTTPError).Message))
			continue
		}
		if len(u.Password) < 8 || len(u.Password) > 72 {
			reject("password harus 8 sampai 72 karakter")
			continue
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
		if err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
		}
		tag, err := h.db.Exec(ctx, `INSERT INTO users (email, name, password, role, created_by)
			SELECT $1::text, $2, $3, 'student', $4 WHERE NOT EXISTS (SELECT 1 FROM users WHERE lower(email) = $1::text)`,
			u.Email, u.Name, string(hash), c.Get("user_id"))
		if err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
		}
		if tag.RowsAffected() == 0 {
			reject("email sudah terdaftar")
			continue
		}
		created++
	}
	return c.JSON(http.StatusOK, map[string]any{"created": created, "failed": failed})
}
