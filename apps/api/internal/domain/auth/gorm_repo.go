package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/my-pets/api/internal/models"
)

type gormRepo struct {
	db *gorm.DB
}

// NewGormRepo crea un repositorio de refresh tokens respaldado por GORM.
func NewGormRepo(db *gorm.DB) RefreshTokenRepository {
	return &gormRepo{db: db}
}

func (r *gormRepo) Create(ctx context.Context, token models.RefreshToken) error {
	if err := r.db.WithContext(ctx).Create(&token).Error; err != nil {
		return fmt.Errorf("auth.RefreshToken.Create: %w", err)
	}
	return nil
}

func (r *gormRepo) GetByHash(ctx context.Context, tokenHash string) (models.RefreshToken, error) {
	var token models.RefreshToken
	result := r.db.WithContext(ctx).Where("token_hash = ?", tokenHash).First(&token)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return models.RefreshToken{}, ErrRefreshTokenNotFound
	}
	if result.Error != nil {
		return models.RefreshToken{}, fmt.Errorf("auth.RefreshToken.GetByHash: %w", result.Error)
	}
	return token, nil
}

func (r *gormRepo) Revoke(ctx context.Context, id string, revokedAt time.Time) error {
	if err := r.db.WithContext(ctx).
		Model(&models.RefreshToken{}).
		Where("id = ? AND revoked_at IS NULL", id).
		Update("revoked_at", revokedAt).Error; err != nil {
		return fmt.Errorf("auth.RefreshToken.Revoke: %w", err)
	}
	return nil
}

func (r *gormRepo) RevokeAllForUser(ctx context.Context, userID string, revokedAt time.Time) error {
	if err := r.db.WithContext(ctx).
		Model(&models.RefreshToken{}).
		Where("user_id = ? AND revoked_at IS NULL", userID).
		Update("revoked_at", revokedAt).Error; err != nil {
		return fmt.Errorf("auth.RefreshToken.RevokeAllForUser: %w", err)
	}
	return nil
}

func (r *gormRepo) Rotate(ctx context.Context, oldTokenID string, newToken models.RefreshToken, revokedAt time.Time) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&models.RefreshToken{}).
			Where("id = ? AND revoked_at IS NULL", oldTokenID).
			Update("revoked_at", revokedAt)
		if result.Error != nil {
			return fmt.Errorf("auth.RefreshToken.Rotate revoke: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			return ErrRefreshTokenNotFound
		}
		if err := tx.Create(&newToken).Error; err != nil {
			return fmt.Errorf("auth.RefreshToken.Rotate create: %w", err)
		}
		return nil
	})
}
