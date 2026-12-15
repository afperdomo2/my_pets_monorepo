package auth

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/my-pets/api/internal/config"
	"github.com/my-pets/api/internal/models"
)

const (
	accessTokenTTL  = 20 * time.Minute
	refreshTokenTTL = 20 * 24 * time.Hour // 20 days

	TokenTypeAccess  = "access"
	TokenTypeRefresh = "refresh"
)

// Claims are the JWT payload fields embedded in both access and refresh tokens.
type Claims struct {
	UserID       string `json:"uid"`
	Email        string `json:"email"`
	IsSystemUser bool   `json:"is_system_user"`
	TokenType    string `json:"typ"`
	jwt.RegisteredClaims
}

// GenerateAccessToken creates a signed JWT access token valid for 20 minutes.
func GenerateAccessToken(cfg *config.Config, u models.User) (string, error) {
	claims := Claims{
		UserID:       u.ID,
		Email:        u.Email,
		IsSystemUser: u.IsSystemUser,
		TokenType:    TokenTypeAccess,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        uuid.NewString(),
			Subject:   fmt.Sprint(u.ID),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(accessTokenTTL)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(cfg.JWTSecret))
}

// GenerateRefreshToken creates a signed JWT refresh token valid for 20 days.
func GenerateRefreshToken(cfg *config.Config, u models.User) (string, error) {
	claims := Claims{
		UserID:       u.ID,
		Email:        u.Email,
		IsSystemUser: u.IsSystemUser,
		TokenType:    TokenTypeRefresh,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        uuid.NewString(),
			Subject:   fmt.Sprint(u.ID),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(refreshTokenTTL)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(cfg.JWTSecret))
}

// ValidateClaims parses and validates a JWT string, returning its claims.
func ValidateClaims(cfg *config.Config, tokenStr string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(cfg.JWTSecret), nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}
	return claims, nil
}

// ValidateAccessToken valida el JWT y exige que sea un access token.
func ValidateAccessToken(cfg *config.Config, tokenStr string) (*Claims, error) {
	claims, err := ValidateClaims(cfg, tokenStr)
	if err != nil {
		return nil, err
	}
	if claims.TokenType != TokenTypeAccess {
		return nil, errors.New("invalid token type")
	}
	return claims, nil
}

// ValidateRefreshToken valida el JWT y exige que sea un refresh token.
func ValidateRefreshToken(cfg *config.Config, tokenStr string) (*Claims, error) {
	claims, err := ValidateClaims(cfg, tokenStr)
	if err != nil {
		return nil, err
	}
	if claims.TokenType != TokenTypeRefresh {
		return nil, errors.New("invalid token type")
	}
	return claims, nil
}

func hashRefreshToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
