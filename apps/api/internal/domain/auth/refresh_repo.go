package auth

import (
	"context"
	"errors"
	"time"

	"github.com/my-pets/api/internal/models"
)

// ErrRefreshTokenNotFound indica que el refresh token no existe en la base.
var ErrRefreshTokenNotFound = errors.New("refresh token not found")

// RefreshTokenRepository define el contrato de persistencia para refresh tokens.
type RefreshTokenRepository interface {
	Create(ctx context.Context, token models.RefreshToken) error
	GetByHash(ctx context.Context, tokenHash string) (models.RefreshToken, error)
	Revoke(ctx context.Context, id string, revokedAt time.Time) error
	RevokeAllForUser(ctx context.Context, userID string, revokedAt time.Time) error
	Rotate(ctx context.Context, oldTokenID string, newToken models.RefreshToken, revokedAt time.Time) error
}
