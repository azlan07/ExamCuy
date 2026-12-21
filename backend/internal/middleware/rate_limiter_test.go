package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"exam-backend/internal/middleware"

	"github.com/labstack/echo/v4"
)

func TestLoginRateLimiter(t *testing.T) {
	e := echo.New()
	limiter := middleware.LoginRateLimiter()

	handler := limiter(func(c echo.Context) error {
		return c.String(http.StatusOK, "ok")
	})

	// A whole lab behind one address fits inside the burst
	for i := 0; i < 120; i++ {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", nil)
		rec := httptest.NewRecorder()
		c := e.NewContext(req, rec)

		err := handler(c)
		if err != nil {
			t.Fatalf("request %d failed unexpectedly: %v", i+1, err)
		}
		if rec.Code != http.StatusOK {
			t.Fatalf("request %d returned status %d, expected %d", i+1, rec.Code, http.StatusOK)
		}
	}

	// 121st request exceeding burst should trigger 429 Too Many Requests in response
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	_ = handler(c)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("expected HTTP 429 TooManyRequests on 121st request, got status %d", rec.Code)
	}
}

func TestUploadRateLimiter(t *testing.T) {
	e := echo.New()
	limiter := middleware.UploadRateLimiter()

	handler := limiter(func(c echo.Context) error {
		return c.String(http.StatusOK, "ok")
	})

	// 10 requests within burst should succeed
	for i := 0; i < 10; i++ {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/exams/1/import-csv", nil)
		rec := httptest.NewRecorder()
		c := e.NewContext(req, rec)

		err := handler(c)
		if err != nil {
			t.Fatalf("request %d failed unexpectedly: %v", i+1, err)
		}
		if rec.Code != http.StatusOK {
			t.Fatalf("request %d returned status %d, expected %d", i+1, rec.Code, http.StatusOK)
		}
	}

	// 11th request exceeding burst should trigger 429 Too Many Requests
	req := httptest.NewRequest(http.MethodPost, "/api/v1/exams/1/import-csv", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	_ = handler(c)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("expected HTTP 429 TooManyRequests on 11th request, got status %d", rec.Code)
	}
}
