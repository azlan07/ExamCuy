package handler

import (
	"net/http"
	"net/mail"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
	"golang.org/x/crypto/bcrypt"
)

type UserHandler struct {
	db *pgxpool.Pool
}

func NewUserHandler(db *pgxpool.Pool) *UserHandler {
	return &UserHandler{db: db}
}

type UserResp struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	Name      string `json:"name"`
	Role      string `json:"role"`
	IsActive  bool   `json:"is_active"`
	CreatedBy string `json:"created_by,omitempty"`
}

func canManageUser(actorRole, targetRole string) bool {
	if actorRole == "super_admin" {
		return true
	}
	if actorRole == "admin" {
		return targetRole == "teacher" || targetRole == "student"
	}
	return false
}

// GET /api/v1/users
func (h *UserHandler) List(c echo.Context) error {
	ctx := c.Request().Context()
	rows, err := h.db.Query(ctx, "SELECT id, email, name, role, is_active, created_by FROM users ORDER BY created_at DESC")
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	defer rows.Close()

	var users []UserResp = []UserResp{}
	for rows.Next() {
		var u UserResp
		var createdBy *string
		if err := rows.Scan(&u.ID, &u.Email, &u.Name, &u.Role, &u.IsActive, &createdBy); err == nil {
			if createdBy != nil {
				u.CreatedBy = *createdBy
			}
			users = append(users, u)
		}
	}

	return c.JSON(http.StatusOK, users)
}

var validRoles = map[string]bool{"super_admin": true, "admin": true, "teacher": true, "student": true}

func validateUser(email, name, role *string) error {
	*email, *name = strings.ToLower(strings.TrimSpace(*email)), strings.TrimSpace(*name)
	if addr, err := mail.ParseAddress(*email); err != nil || addr.Address != *email {
		return echo.NewHTTPError(http.StatusBadRequest, "email tidak valid")
	}
	if *name == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "nama wajib diisi")
	}
	if !validRoles[*role] {
		return echo.NewHTTPError(http.StatusBadRequest, "role tidak valid")
	}
	return nil
}

type CreateUserReq struct {
	Email    string `json:"email"`
	Name     string `json:"name"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

// POST /api/v1/users
func (h *UserHandler) Create(c echo.Context) error {
	var req CreateUserReq
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request")
	}

	actorRole, ok := c.Get("role").(string)
	if !ok {
		return echo.NewHTTPError(http.StatusUnauthorized, "unauthorized")
	}

	if !canManageUser(actorRole, req.Role) {
		return echo.NewHTTPError(http.StatusForbidden, "tidak berhak membuat user dengan role "+req.Role)
	}

	if err := validateUser(&req.Email, &req.Name, &req.Role); err != nil {
		return err
	}
	if len(req.Password) < 8 {
		return echo.NewHTTPError(http.StatusBadRequest, "password minimal 8 karakter")
	}

	hashedPass, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to hash password")
	}

	actorID, _ := c.Get("user_id").(string)
	ctx := c.Request().Context()

	var newID string
	err = h.db.QueryRow(ctx, `
		INSERT INTO users (email, name, password, role, is_active, created_by)
		VALUES ($1, $2, $3, $4, true, $5)
		RETURNING id
	`, req.Email, req.Name, string(hashedPass), req.Role, actorID).Scan(&newID)

	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, map[string]string{"id": newID, "status": "success"})
}

type UpdateUserReq struct {
	Email string `json:"email"`
	Name  string `json:"name"`
	Role  string `json:"role"`
}

// PUT /api/v1/users/:id
func (h *UserHandler) Update(c echo.Context) error {
	id := c.Param("id")
	var req UpdateUserReq
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request")
	}

	actorRole, ok := c.Get("role").(string)
	if !ok {
		return echo.NewHTTPError(http.StatusUnauthorized, "unauthorized")
	}

	ctx := c.Request().Context()

	var currentRole string
	err := h.db.QueryRow(ctx, "SELECT role FROM users WHERE id = $1", id).Scan(&currentRole)
	if err != nil {
		if err == pgx.ErrNoRows {
			return echo.NewHTTPError(http.StatusNotFound, "user not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	if !canManageUser(actorRole, currentRole) {
		return echo.NewHTTPError(http.StatusForbidden, "tidak berhak mengedit user dengan role "+currentRole)
	}
	if req.Role != currentRole && !canManageUser(actorRole, req.Role) {
		return echo.NewHTTPError(http.StatusForbidden, "tidak berhak mengubah menjadi role "+req.Role)
	}

	if err := validateUser(&req.Email, &req.Name, &req.Role); err != nil {
		return err
	}

	_, err = h.db.Exec(ctx, `
		UPDATE users 
		SET email = $1, name = $2, role = $3::text, updated_at = NOW(),
			token_version = token_version + CASE WHEN role <> $3::text THEN 1 ELSE 0 END
		WHERE id = $4
	`, req.Email, req.Name, req.Role, id)

	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, map[string]string{"id": id, "status": "success"})
}

// PATCH /api/v1/users/:id/deactivate
func (h *UserHandler) Deactivate(c echo.Context) error {
	id := c.Param("id")

	actorRole, ok := c.Get("role").(string)
	if !ok {
		return echo.NewHTTPError(http.StatusUnauthorized, "unauthorized")
	}

	ctx := c.Request().Context()

	var currentRole string
	var isActive bool
	err := h.db.QueryRow(ctx, "SELECT role, is_active FROM users WHERE id = $1", id).Scan(&currentRole, &isActive)
	if err != nil {
		if err == pgx.ErrNoRows {
			return echo.NewHTTPError(http.StatusNotFound, "user not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	if !canManageUser(actorRole, currentRole) {
		return echo.NewHTTPError(http.StatusForbidden, "tidak berhak menonaktifkan user dengan role "+currentRole)
	}

	newStatus := !isActive

	_, err = h.db.Exec(ctx, "UPDATE users SET is_active = $1, token_version = token_version + 1, updated_at = NOW() WHERE id = $2", newStatus, id)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, map[string]any{"id": id, "is_active": newStatus, "status": "success"})
}
