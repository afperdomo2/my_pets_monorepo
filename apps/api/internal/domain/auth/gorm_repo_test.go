//go:build integration

package auth

import (
	"context"
	"testing"
	"time"

	"github.com/my-pets/api/internal/database/testutil"
	"github.com/my-pets/api/internal/models"
	"github.com/stretchr/testify/require"
)

func TestGormRepo_RefreshTokenLifecycle(t *testing.T) {
	db, cleanup := testutil.NewPostgres(t)
	defer cleanup()

	require.NoError(t, db.Create(&models.User{ID: "00000000-0000-0000-0000-000000000001", Name: "U", Email: "u@test.com"}).Error)
	repo := NewGormRepo(db)
	now := time.Now().UTC()
	userID := "00000000-0000-0000-0000-000000000001"

	first := models.RefreshToken{
		UserID: userID, TokenHash: hashRefreshToken("token-1"), FamilyID: "00000000-0000-0000-0000-000000000010",
		ExpiresAt: now.Add(time.Hour),
	}
	require.NoError(t, repo.Create(context.Background(), first))

	got, err := repo.GetByHash(context.Background(), hashRefreshToken("token-1"))
	require.NoError(t, err)
	require.Equal(t, userID, got.UserID)
	require.Nil(t, got.RevokedAt)

	second := models.RefreshToken{
		UserID: userID, TokenHash: hashRefreshToken("token-2"), FamilyID: got.FamilyID,
		ExpiresAt: now.Add(2 * time.Hour),
	}
	require.NoError(t, repo.Rotate(context.Background(), got.ID, second, now))
	old, err := repo.GetByHash(context.Background(), hashRefreshToken("token-1"))
	require.NoError(t, err)
	require.NotNil(t, old.RevokedAt)

	// Reutilizar el token ya rotado no puede volver a rotarse.
	err = repo.Rotate(context.Background(), got.ID, second, now)
	require.ErrorIs(t, err, ErrRefreshTokenNotFound)

	require.NoError(t, repo.RevokeAllForUser(context.Background(), userID, now))
	active, err := repo.GetByHash(context.Background(), hashRefreshToken("token-2"))
	require.NoError(t, err)
	require.NotNil(t, active.RevokedAt)
}
