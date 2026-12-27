// Package server wires the HTTP routes; main and the integration tests share it.
package server

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"exam-backend/internal/auth"
	"exam-backend/internal/config"
	"exam-backend/internal/handler"
	"exam-backend/internal/middleware"
	"exam-backend/internal/ws"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
	echomw "github.com/labstack/echo/v4/middleware"
)

// errorHandler keeps database details in the log and out of responses.
func errorHandler(e *echo.Echo) echo.HTTPErrorHandler {
	return func(err error, c echo.Context) {
		var he *echo.HTTPError
		if errors.As(err, &he) && he.Code >= http.StatusInternalServerError {
			detail, _ := he.Message.(string)
			switch {
			case strings.Contains(detail, "SQLSTATE 23505"):
				err = echo.NewHTTPError(http.StatusConflict, "data sudah ada")
			case strings.Contains(detail, "SQLSTATE 22P02"), strings.Contains(detail, "SQLSTATE 23503"), strings.Contains(detail, "SQLSTATE 23514"):
				err = echo.NewHTTPError(http.StatusBadRequest, "data tidak valid")
			default:
				c.Logger().Errorf("%s %s: %s", c.Request().Method, c.Path(), detail)
				err = echo.NewHTTPError(he.Code, "terjadi kesalahan pada server")
			}
		}
		e.DefaultHTTPErrorHandler(err, c)
	}
}

func New(cfg *config.Config, db *pgxpool.Pool) (*echo.Echo, *ws.Hub) {
	e := echo.New()
	e.HideBanner = true
	// No reverse proxy in front: never believe X-Forwarded-For.
	e.IPExtractor = echo.ExtractIPDirect()
	e.HTTPErrorHandler = errorHandler(e)

	// ${path} only, so tokens in query strings never reach the log.
	e.Use(echomw.LoggerWithConfig(echomw.LoggerConfig{Format: "${time_rfc3339} ${remote_ip} ${method} ${path} ${status} ${latency_human}\n"}))
	e.Use(echomw.Recover())
	// Uploads stream to disk and enforce their own limit per file type.
	e.Use(echomw.BodyLimitWithConfig(echomw.BodyLimitConfig{Limit: "2M", Skipper: func(c echo.Context) bool { return c.Path() == "/api/v1/media" }}))
	e.Use(echomw.CORSWithConfig(echomw.CORSConfig{AllowOrigins: cfg.CORSOrigins}))
	e.Use(echomw.GzipWithConfig(echomw.GzipConfig{Skipper: func(c echo.Context) bool {
		// Media is already compressed, and audio seeking needs byte ranges.
		return c.Path() == "/api/v1/ws" || c.Path() == "/api/media/:name"
	}}))
	if cfg.StaticDir != "" {
		e.Use(echomw.StaticWithConfig(echomw.StaticConfig{
			Root:  cfg.StaticDir,
			HTML5: true, // client-side routes fall back to index.html
			Skipper: func(c echo.Context) bool {
				return strings.HasPrefix(c.Request().URL.Path, "/api/")
			},
		}))
	}

	jwtManager := auth.NewJWTManager(cfg.JWTSecret, auth.AccessTTL)
	hub := ws.NewHub(db, cfg.CORSOrigins)

	authHandler := handler.NewAuthHandler(db, jwtManager)
	examHandler := handler.NewExamHandler(db)
	questionHandler := handler.NewQuestionHandler(db)
	categoryHandler := handler.NewCategoryHandler(db)
	userHandler := handler.NewUserHandler(db)
	schoolHandler := handler.NewSchoolHandler(db)
	mediaHandler := handler.NewMediaHandler(cfg.UploadDir)

	e.GET("/api/health", func(c echo.Context) error {
		ctx, cancel := context.WithTimeout(c.Request().Context(), 2*time.Second)
		defer cancel()
		if err := db.Ping(ctx); err != nil {
			return c.JSON(http.StatusServiceUnavailable, map[string]string{"status": "database unavailable"})
		}
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})

	loginLimit := middleware.LoginRateLimiter()
	for _, prefix := range []string{"/api/v1/auth", "/api/auth"} {
		e.POST(prefix+"/login", authHandler.Login, loginLimit)
		e.POST(prefix+"/refresh", authHandler.Refresh)
	}

	e.GET("/api/media/:name", mediaHandler.Serve)
	e.GET("/api/v1/school", schoolHandler.Get)

	api := e.Group("/api/v1", middleware.JWTAuth(jwtManager, db))
	staff := middleware.RoleAuth("teacher", "admin", "super_admin")

	// Every signed-in role; handlers narrow students to their own exams.
	api.POST("/auth/logout", authHandler.Logout)
	api.POST("/auth/password", authHandler.ChangePassword, staff)
	api.GET("/exams", examHandler.List)
	api.GET("/exams/:id", examHandler.Get)
	api.POST("/exams/:id/start", examHandler.Start)
	api.POST("/exams/:id/submit", examHandler.Submit)
	api.GET("/exams/:id/result", examHandler.GetExamResult)
	api.GET("/ws", hub.HandleConnection)

	ownExam := middleware.Owns(db, "exams")
	api.POST("/exams/:id/violation", hub.Violation, middleware.RoleAuth("student"))
	api.GET("/exams/proctor/active", examHandler.ListActiveParticipants, staff)
	api.GET("/exams/proctor/audit-logs", examHandler.ListProctorAuditLogs, staff)
	api.POST("/exams", examHandler.Create, staff)
	api.PUT("/exams/:id", examHandler.Update, staff, ownExam)
	api.DELETE("/exams/:id", examHandler.Delete, staff, ownExam)
	api.PATCH("/exams/:id/publish", examHandler.Publish, staff, ownExam)
	api.POST("/exams/:id/regenerate-token", examHandler.RegenerateToken, staff, ownExam)
	upload := middleware.UploadRateLimiter()
	api.POST("/exams/:id/import-csv", examHandler.ImportCSV, staff, ownExam, upload)
	api.PATCH("/exams/:id/import-csv", examHandler.ImportCSV, staff, ownExam, upload)
	api.GET("/exams/grading/essays", examHandler.ListSubmittedEssays, staff)
	api.POST("/exams/grading/submit", examHandler.SubmitScore, staff)
	api.PATCH("/exams/:id/publish-results", examHandler.PublishResults, staff, ownExam)
	api.PATCH("/exams/:id/unpublish", examHandler.Unpublish, staff, ownExam)
	api.GET("/exams/:id/submissions", examHandler.ListSubmissions, staff, ownExam)
	api.POST("/exams/:id/regrade", examHandler.Regrade, staff, ownExam)
	api.POST("/exams/:id/participants/:user_id/reopen", examHandler.Reopen, staff, ownExam)
	api.GET("/exams/:id/analysis", examHandler.Analysis, staff, ownExam)
	api.POST("/exams/:id/extra-time", hub.ExtraTime, staff, ownExam)
	api.POST("/exams/:id/announce", hub.Announce, staff, ownExam)
	api.GET("/students", authHandler.ListStudents, staff)
	api.POST("/media", mediaHandler.Upload, staff)
	api.PUT("/school", schoolHandler.Update, middleware.RoleAuth("super_admin", "admin"))

	users := api.Group("/users", middleware.RoleAuth("super_admin", "admin"))
	users.GET("", userHandler.List)
	users.POST("", userHandler.Create)
	users.POST("/import", userHandler.Import)
	users.POST("/cards", userHandler.Cards)
	users.PATCH("/class", userHandler.RenameClass)
	users.PUT("/:id", userHandler.Update)
	users.PATCH("/:id/deactivate", userHandler.Deactivate)

	api.GET("/questions", questionHandler.List, staff)
	api.POST("/questions", questionHandler.Create, staff)
	api.PUT("/questions/:id", questionHandler.Update, staff, middleware.Owns(db, "question_bank"))
	api.DELETE("/questions/:id", questionHandler.Delete, staff, middleware.Owns(db, "question_bank"))

	api.GET("/question-categories", categoryHandler.List, staff)
	api.POST("/question-categories", categoryHandler.Create, staff)
	api.PUT("/question-categories/:id", categoryHandler.Update, staff, middleware.Owns(db, "question_categories"))
	api.DELETE("/question-categories/:id", categoryHandler.Delete, staff, middleware.Owns(db, "question_categories"))

	return e, hub
}
