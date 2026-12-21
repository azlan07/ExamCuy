package auth_test

import (
	"testing"
	"time"

	"exam-backend/internal/auth"
)

func TestJWTManager_GenerateAndValidate(t *testing.T) {
	secret := "super-secret-test-key-12345"
	manager := auth.NewJWTManager(secret, 15*time.Minute)

	userID := "user-uuid-123"
	role := "student"
	email := "student@example.com"

	token, err := manager.Generate(userID, role, email, 15*time.Minute)
	if err != nil {
		t.Fatalf("failed to generate token: %v", err)
	}
	if token == "" {
		t.Fatal("generated token is empty")
	}

	claims, err := manager.Validate(token)
	if err != nil {
		t.Fatalf("failed to validate token: %v", err)
	}

	if claims.UserID != userID {
		t.Errorf("expected userID %q, got %q", userID, claims.UserID)
	}
	if claims.Role != role {
		t.Errorf("expected role %q, got %q", role, claims.Role)
	}
	if claims.Email != email {
		t.Errorf("expected email %q, got %q", email, claims.Email)
	}
}

func TestJWTManager_ExpiredToken(t *testing.T) {
	secret := "super-secret-test-key-12345"
	manager := auth.NewJWTManager(secret, 15*time.Minute)

	token, err := manager.Generate("user-1", "student", "a@a.com", -1*time.Minute)
	if err != nil {
		t.Fatalf("failed to generate expired token: %v", err)
	}

	_, err = manager.Validate(token)
	if err == nil {
		t.Fatal("expected error validating expired token, got nil")
	}
}

func TestJWTManager_InvalidSecret(t *testing.T) {
	manager1 := auth.NewJWTManager("secret-key-1", 15*time.Minute)
	manager2 := auth.NewJWTManager("secret-key-2", 15*time.Minute)

	token, err := manager1.Generate("user-1", "student", "a@a.com", 15*time.Minute)
	if err != nil {
		t.Fatalf("failed to generate token: %v", err)
	}

	_, err = manager2.Validate(token)
	if err == nil {
		t.Fatal("expected signature invalid error, got nil")
	}
}
