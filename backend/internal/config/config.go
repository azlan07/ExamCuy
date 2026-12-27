package config

import (
	"errors"
	"os"
	"strconv"
	"strings"
)

const insecureDefaultSecret = "exam-jwt-secret-change-in-production"

type Config struct {
	Port          int
	DatabaseURL   string
	JWTSecret     string
	CORSOrigins   []string
	StaticDir     string
	UploadDir     string
	MigrationsDir string
	SeedDemo      bool
	AdminEmail    string
	AdminPassword string
}

func Load() *Config {
	return &Config{
		Port:          getEnvInt("PORT", 8080),
		DatabaseURL:   getEnv("DATABASE_URL", "postgres://exam:exam_secret@localhost:5432/exam_db?sslmode=disable"),
		JWTSecret:     os.Getenv("JWT_SECRET"),
		CORSOrigins:   strings.Split(getEnv("CORS_ORIGINS", "http://localhost:5173,http://127.0.0.1:5173"), ","),
		StaticDir:     os.Getenv("STATIC_DIR"),
		UploadDir:     getEnv("UPLOAD_DIR", "uploads"),
		MigrationsDir: getEnv("MIGRATIONS_DIR", "sql/migrations"),
		SeedDemo:      os.Getenv("SEED_DEMO") == "true",
		AdminEmail:    os.Getenv("ADMIN_EMAIL"),
		AdminPassword: os.Getenv("ADMIN_PASSWORD"),
	}
}

// Validate refuses to run with a forgeable signing secret.
func (c *Config) Validate() error {
	if len(c.JWTSecret) < 16 || c.JWTSecret == insecureDefaultSecret || strings.HasPrefix(c.JWTSecret, "change") {
		return errors.New("JWT_SECRET must be set to a random value of at least 16 characters (try: openssl rand -hex 32)")
	}
	return nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return fallback
}
