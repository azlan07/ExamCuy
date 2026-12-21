package auth

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	Access  = "access"
	Refresh = "refresh"

	AccessTTL  = 15 * time.Minute
	RefreshTTL = 7 * 24 * time.Hour
)

type Claims struct {
	Type    string `json:"typ"`
	Version int    `json:"ver"`
	UserID  string `json:"user_id"`
	Role    string `json:"role"`
	Email   string `json:"email"`
	jwt.RegisteredClaims
}

type JWTManager struct {
	secret   []byte
	duration time.Duration
}

func NewJWTManager(secret string, duration time.Duration) *JWTManager {
	return &JWTManager{
		secret:   []byte(secret),
		duration: duration,
	}
}

// Pair issues an access and a refresh token for the same session version.
func (m *JWTManager) Pair(userID, role, email string, version int) (string, string, error) {
	access, err := m.sign(Access, userID, role, email, version, AccessTTL)
	if err != nil {
		return "", "", err
	}
	refresh, err := m.sign(Refresh, userID, role, email, version, RefreshTTL)
	return access, refresh, err
}

// Generate issues a single access token.
func (m *JWTManager) Generate(userID, role, email string, duration time.Duration) (string, error) {
	return m.sign(Access, userID, role, email, 0, duration)
}

// ValidateType rejects a token used for the wrong purpose.
func (m *JWTManager) ValidateType(tokenStr, kind string) (*Claims, error) {
	claims, err := m.Validate(tokenStr)
	if err == nil && claims.Type != kind {
		return nil, jwt.ErrTokenInvalidClaims
	}
	return claims, err
}

func (m *JWTManager) sign(kind, userID, role, email string, version int, duration time.Duration) (string, error) {
	claims := &Claims{
		Type:    kind,
		Version: version,
		UserID:  userID,
		Role:    role,
		Email:   email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(duration)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "exam-backend",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(m.secret)
}

func (m *JWTManager) Validate(tokenStr string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return m.secret, nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, jwt.ErrSignatureInvalid
	}

	return claims, nil
}
