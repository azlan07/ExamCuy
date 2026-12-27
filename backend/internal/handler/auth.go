package handler

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"exam-backend/internal/auth"
	"exam-backend/internal/model"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
	echomw "github.com/labstack/echo/v4/middleware"
	"golang.org/x/crypto/bcrypt"
	"golang.org/x/time/rate"
)

type AuthHandler struct {
	db         *pgxpool.Pool
	jwtManager *auth.JWTManager
	// per email+IP, so one attacker cannot lock a whole lab or another machine out
	attempts *echomw.RateLimiterMemoryStore
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Token        string `json:"token"`
	RefreshToken string `json:"refresh_token"`
	User         struct {
		ID    string `json:"id"`
		Email string `json:"email"`
		Name  string `json:"name"`
		Role  string `json:"role"`
		Class string `json:"class_name"`
	} `json:"user"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type RefreshResponse struct {
	Token        string `json:"token"`
	RefreshToken string `json:"refresh_token"`
}

func NewAuthHandler(db *pgxpool.Pool, jwtManager *auth.JWTManager) *AuthHandler {
	return &AuthHandler{db: db, jwtManager: jwtManager, attempts: echomw.NewRateLimiterMemoryStoreWithConfig(
		echomw.RateLimiterMemoryStoreConfig{Rate: rate.Limit(5.0 / 60.0), Burst: 10, ExpiresIn: 5 * time.Minute})}
}

func (h *AuthHandler) Login(c echo.Context) error {
	var req LoginRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request")
	}

	if req.Email == "" || req.Password == "" {
		return echo.NewHTTPError(http.StatusUnauthorized, "isi email atau NIS dan password")
	}

	if ok, _ := h.attempts.Allow(strings.ToLower(req.Email) + "|" + c.RealIP()); !ok {
		return echo.NewHTTPError(http.StatusTooManyRequests, "terlalu banyak percobaan login, coba lagi sebentar")
	}

	// 1. Query user credentials from DB with case-insensitive email matching
	var user model.User
	var version int
	err := h.db.QueryRow(c.Request().Context(),
		"SELECT id, email, name, password, role, class_name, is_active, token_version FROM users WHERE LOWER(email) = LOWER($1)",
		strings.TrimSpace(req.Email)).Scan(&user.ID, &user.Email, &user.Name, &user.Password, &user.Role, &user.ClassName, &user.IsActive, &version)

	if err != nil {
		// Do not leak user existence, return generic unauthorized
		return echo.NewHTTPError(http.StatusUnauthorized, "invalid email or password")
	}

	if !user.IsActive {
		return echo.NewHTTPError(http.StatusForbidden, "akun Anda telah dinonaktifkan oleh administrator")
	}

	// 2. Verify password with bcrypt
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password))
	if err != nil {
		return echo.NewHTTPError(http.StatusUnauthorized, "invalid email or password")
	}

	token, refreshToken, err := h.jwtManager.Pair(user.ID, user.Role, user.Email, version)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "token generation failed")
	}

	resp := LoginResponse{
		Token:        token,
		RefreshToken: refreshToken,
	}
	resp.User.ID = user.ID
	resp.User.Email = user.Email
	resp.User.Name = user.Name
	resp.User.Role = user.Role
	resp.User.Class = user.ClassName

	return c.JSON(http.StatusOK, resp)
}

func (h *AuthHandler) Refresh(c echo.Context) error {
	var req RefreshRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request")
	}

	if req.RefreshToken == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "refresh token is required")
	}

	claims, err := h.jwtManager.ValidateType(req.RefreshToken, auth.Refresh)
	if err != nil {
		return echo.NewHTTPError(http.StatusUnauthorized, "invalid or expired refresh token")
	}

	// Role and revocation come from the database, never from the old token.
	var isActive bool
	var role, email string
	var version int
	err = h.db.QueryRow(c.Request().Context(), "SELECT is_active, role, email, token_version FROM users WHERE id = $1", claims.UserID).Scan(&isActive, &role, &email, &version)
	if err != nil {
		return echo.NewHTTPError(http.StatusUnauthorized, "user no longer exists")
	}
	if !isActive {
		return echo.NewHTTPError(http.StatusForbidden, "akun Anda telah dinonaktifkan oleh administrator")
	}
	if version != claims.Version {
		return echo.NewHTTPError(http.StatusUnauthorized, "sesi sudah dicabut, silakan login ulang")
	}

	accessToken, newRefreshToken, err := h.jwtManager.Pair(claims.UserID, role, email, version)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "token generation failed")
	}

	return c.JSON(http.StatusOK, RefreshResponse{
		Token:        accessToken,
		RefreshToken: newRefreshToken,
	})
}

func (h *AuthHandler) ListStudents(c echo.Context) error {
	ctx := c.Request().Context()
	rows, err := h.db.Query(ctx, "SELECT id, email, name, role, class_name, is_active FROM users WHERE role = 'student' AND is_active ORDER BY class_name, name")
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	defer rows.Close()

	type StudentResp struct {
		ID       string `json:"id"`
		Email    string `json:"email"`
		Name     string `json:"name"`
		Role     string `json:"role"`
		Class    string `json:"class_name"`
		IsActive bool   `json:"is_active"`
	}

	var students []StudentResp = []StudentResp{}
	for rows.Next() {
		var s StudentResp
		if err := rows.Scan(&s.ID, &s.Email, &s.Name, &s.Role, &s.Class, &s.IsActive); err == nil {
			students = append(students, s)
		}
	}

	return c.JSON(http.StatusOK, students)
}

// POST /api/v1/auth/password changes the caller's own password and ends their other sessions.
func (h *AuthHandler) ChangePassword(c echo.Context) error {
	var req struct {
		Current string `json:"current_password"`
		New     string `json:"new_password"`
	}
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request")
	}
	ctx := c.Request().Context()
	id, _ := c.Get("user_id").(string)
	if ok, _ := h.attempts.Allow("password|" + id); !ok {
		return echo.NewHTTPError(http.StatusTooManyRequests, "terlalu banyak percobaan, coba lagi sebentar")
	}
	var old string
	if err := h.db.QueryRow(ctx, "SELECT password FROM users WHERE id = $1", id).Scan(&old); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	if bcrypt.CompareHashAndPassword([]byte(old), []byte(req.Current)) != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "password lama salah")
	}
	hash, err := hashPassword(req.New)
	if err != nil {
		return err
	}
	var role, email string
	var version int
	if err := h.db.QueryRow(ctx, `UPDATE users SET password = $2, token_version = token_version + 1, updated_at = NOW()
		WHERE id = $1 RETURNING role, email, token_version`, id, hash).Scan(&role, &email, &version); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	token, refresh, err := h.jwtManager.Pair(id, role, email, version)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusOK, RefreshResponse{Token: token, RefreshToken: refresh})
}

// Logout revokes every access and refresh token of the current user.
func (h *AuthHandler) Logout(c echo.Context) error {
	if _, err := h.db.Exec(c.Request().Context(), "UPDATE users SET token_version = token_version + 1 WHERE id = $1", c.Get("user_id")); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return c.NoContent(http.StatusNoContent)
}

// BootstrapAdmin creates the first super_admin from ADMIN_EMAIL and ADMIN_PASSWORD.
// It does nothing once any super_admin exists.
func BootstrapAdmin(ctx context.Context, db *pgxpool.Pool, email, password string) error {
	if email == "" || password == "" {
		return nil
	}
	if len(password) < 8 {
		return errors.New("ADMIN_PASSWORD must be at least 8 characters")
	}
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	tag, err := db.Exec(ctx, `INSERT INTO users (email, name, password, role)
		SELECT $1, 'Super Admin', $2, 'super_admin'
		WHERE NOT EXISTS (SELECT 1 FROM users WHERE role = 'super_admin')
		ON CONFLICT (email) DO NOTHING`, strings.ToLower(email), string(hashed))
	if err == nil && tag.RowsAffected() > 0 {
		log.Printf("created super_admin %s", email)
	}
	return err
}

// SeedUsers inserts demo users (student/teacher, password "password") into an empty
// users table. Only called when SEED_DEMO=true.
func SeedUsers(db *pgxpool.Pool) error {
	var count int
	err := db.QueryRow(context.Background(), "SELECT COUNT(*) FROM users").Scan(&count)
	if err != nil {
		return err
	}

	if count == 0 {
		log.Println("Users table is empty. Seeding default demo credentials...")

		hashedPass, err := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.DefaultCost)
		if err != nil {
			return err
		}

		_, err = db.Exec(context.Background(), `
			INSERT INTO users (id, email, name, password, role) VALUES 
			('d3b07384-d113-4ec5-a55d-e0c159828551', 'siswa@cuyexam.test', 'SISWA DEMO', $1, 'student'),
			('d3b07384-d113-4ec5-a55d-e0c159828552', 'teacher@cuyexam.test', 'TEACHER DEMO', $1, 'teacher')
		`, string(hashedPass))

		if err != nil {
			return err
		}
		log.Println("Successfully seeded demo users with password 'password'")
	}

	return nil
}
