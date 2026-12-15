package auth

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/my-pets/api/internal/config"
	"github.com/my-pets/api/internal/domain/user"
	"github.com/my-pets/api/internal/models"
	"github.com/my-pets/api/internal/validation"
	"golang.org/x/crypto/bcrypt"
)

// Handler holds auth handler dependencies.
type Handler struct {
	cfg         *config.Config
	userRepo    user.Repository
	refreshRepo RefreshTokenRepository
}

// NewHandler creates a new auth Handler.
func NewHandler(cfg *config.Config, userRepo user.Repository, refreshRepo RefreshTokenRepository) *Handler {
	return &Handler{cfg: cfg, userRepo: userRepo, refreshRepo: refreshRepo}
}

// LoginPayload is the request body for local login.
type LoginPayload struct {
	Email    string `json:"email"    binding:"required,email"`
	Password string `json:"password" binding:"required,min=1"`
}

func setAuthCookies(c *gin.Context, access, refresh string, secure bool) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     "access_token",
		Value:    access,
		Path:     "/",
		MaxAge:   int(accessTokenTTL.Seconds()),
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	})
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     "refresh_token",
		Value:    refresh,
		Path:     "/api/v1/auth/refresh",
		MaxAge:   int(refreshTokenTTL.Seconds()),
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	})
}

func isSecureRequest(c *gin.Context, cfg *config.Config) bool {
	if c.Request != nil && c.Request.TLS != nil {
		return true
	}
	if strings.EqualFold(strings.TrimSpace(c.GetHeader("CloudFront-Forwarded-Proto")), "https") {
		return true
	}
	if proto := c.GetHeader("X-Forwarded-Proto"); proto != "" {
		if first, _, _ := strings.Cut(proto, ","); strings.EqualFold(strings.TrimSpace(first), "https") {
			return true
		}
	}
	return cfg != nil && strings.HasPrefix(strings.ToLower(cfg.AppURL), "https://")
}

func clearAuthCookies(c *gin.Context, secure bool) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     "access_token",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	})
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     "refresh_token",
		Value:    "",
		Path:     "/api/v1/auth/refresh",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	})
}

func newRefreshTokenRecord(userID, token, familyID string, now time.Time) models.RefreshToken {
	if familyID == "" {
		familyID = uuid.NewString()
	}
	return models.RefreshToken{
		UserID:    userID,
		TokenHash: hashRefreshToken(token),
		FamilyID:  familyID,
		ExpiresAt: now.Add(refreshTokenTTL),
	}
}

func issueTokenPair(ctx context.Context, cfg *config.Config, refreshRepo RefreshTokenRepository, u models.User, familyID string) (access, refresh string, err error) {
	access, err = GenerateAccessToken(cfg, u)
	if err != nil {
		return "", "", err
	}
	refresh, err = GenerateRefreshToken(cfg, u)
	if err != nil {
		return "", "", err
	}
	record := newRefreshTokenRecord(u.ID, refresh, familyID, time.Now().UTC())
	if err := refreshRepo.Create(ctx, record); err != nil {
		return "", "", err
	}
	return access, refresh, nil
}

// Login handles POST /api/v1/auth/login
//
//	@Summary	Iniciar sesión con email y contraseña
//	@Description	Autentica al usuario con email y contraseña, y establece cookies de acceso y refresh.
//	@Tags		auth
//	@Accept		json
//	@Produce	json
//	@Param		credentials	body		LoginPayload			true	"Credenciales de acceso"
//	@Success	200			{object}	map[string]interface{}	"data: User"
//	@Failure	400			{object}	map[string]string		"error de validación"
//	@Failure	401			{object}	map[string]string		"credenciales inválidas"
//	@Router		/api/v1/auth/login [post]
func (h *Handler) Login(c *gin.Context) {
	var payload LoginPayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": validation.Translate(err)})
		return
	}

	ctx := c.Request.Context()
	hash, err := h.userRepo.GetPasswordByEmail(ctx, payload.Email)
	if errors.Is(err, user.ErrNotFound) || errors.Is(err, user.ErrWrongProvider) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "login failed"})
		return
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(payload.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}
	u, err := h.userRepo.GetByEmail(ctx, payload.Email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "login failed"})
		return
	}
	h.issueTokensAndRespond(c, u)
}

// Logout handles POST /api/v1/auth/logout
//
//	@Summary	Cerrar sesión — limpia las cookies de autenticación
//	@Description	Cierra la sesión eliminando las cookies de autenticación y revocando el refresh token.
//	@Tags		auth
//	@Produce	json
//	@Security	CookieAuth
//	@Success	200	{object}	map[string]string	"message: logged out"
//	@Failure	401	{object}	map[string]string	"autenticación requerida"
//	@Router		/api/v1/auth/logout [post]
func (h *Handler) Logout(c *gin.Context) {
	ctx := c.Request.Context()
	if tokenCookie, err := c.Cookie("refresh_token"); err == nil && tokenCookie != "" {
		if record, err := h.refreshRepo.GetByHash(ctx, hashRefreshToken(tokenCookie)); err == nil {
			_ = h.refreshRepo.Revoke(ctx, record.ID, time.Now().UTC())
		}
	}
	clearAuthCookies(c, isSecureRequest(c, h.cfg))
	c.JSON(http.StatusOK, gin.H{"message": "logged out"})
}

// Refresh handles POST /api/v1/auth/refresh
//
//	@Summary	Renovar token de acceso usando la cookie de refresh
//	@Description	Valida y rota el refresh token. Si detecta reutilización de un token revocado, revoca todas las sesiones del usuario.
//	@Tags		auth
//	@Produce	json
//	@Success	200	{object}	map[string]interface{}	"data: User"
//	@Failure	401	{object}	map[string]string		"token de refresh inválido o expirado"
//	@Router		/api/v1/auth/refresh [post]
func (h *Handler) Refresh(c *gin.Context) {
	cookie, err := c.Cookie("refresh_token")
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "no refresh token"})
		return
	}
	claims, err := ValidateRefreshToken(h.cfg, cookie)
	if err != nil {
		clearAuthCookies(c, isSecureRequest(c, h.cfg))
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired refresh token"})
		return
	}
	ctx := c.Request.Context()
	now := time.Now().UTC()
	record, err := h.refreshRepo.GetByHash(ctx, hashRefreshToken(cookie))
	if errors.Is(err, ErrRefreshTokenNotFound) {
		clearAuthCookies(c, isSecureRequest(c, h.cfg))
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired refresh token"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "login failed"})
		return
	}
	if record.UserID != claims.UserID {
		_ = h.refreshRepo.RevokeAllForUser(ctx, claims.UserID, now)
		clearAuthCookies(c, isSecureRequest(c, h.cfg))
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired refresh token"})
		return
	}
	if record.RevokedAt != nil {
		_ = h.refreshRepo.RevokeAllForUser(ctx, record.UserID, now)
		clearAuthCookies(c, isSecureRequest(c, h.cfg))
		c.JSON(http.StatusUnauthorized, gin.H{"error": "refresh token reuse detected"})
		return
	}
	if now.After(record.ExpiresAt) {
		_ = h.refreshRepo.Revoke(ctx, record.ID, now)
		clearAuthCookies(c, isSecureRequest(c, h.cfg))
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired refresh token"})
		return
	}
	u, err := h.userRepo.GetByID(ctx, claims.UserID)
	if err != nil {
		clearAuthCookies(c, isSecureRequest(c, h.cfg))
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not found"})
		return
	}
	access, err := GenerateAccessToken(h.cfg, u)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
		return
	}
	refresh, err := GenerateRefreshToken(h.cfg, u)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
		return
	}
	newRecord := newRefreshTokenRecord(u.ID, refresh, record.FamilyID, now)
	if err := h.refreshRepo.Rotate(ctx, record.ID, newRecord, now); err != nil {
		if errors.Is(err, ErrRefreshTokenNotFound) {
			_ = h.refreshRepo.RevokeAllForUser(ctx, u.ID, now)
		}
		clearAuthCookies(c, isSecureRequest(c, h.cfg))
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired refresh token"})
		return
	}
	setAuthCookies(c, access, refresh, isSecureRequest(c, h.cfg))
	c.JSON(http.StatusOK, gin.H{
		"data":       u,
		"expires_in": int(time.Now().Add(accessTokenTTL).Unix()),
	})
}

// Me handles GET /api/v1/auth/me
//
//	@Summary	Obtener el usuario actualmente autenticado
//	@Description	Obtiene los datos del usuario autenticado mediante las cookies de sesión.
//	@Tags		auth
//	@Produce	json
//	@Security	CookieAuth
//	@Success	200	{object}	map[string]interface{}	"data: User"
//	@Failure	401	{object}	map[string]string		"no autorizado"
//	@Router		/api/v1/auth/me [get]
func (h *Handler) Me(c *gin.Context) {
	userID, _ := c.Get("userID")
	u, err := h.userRepo.GetByID(c.Request.Context(), userID.(string))
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": u})
}

// UpdateProfile handles PUT /api/v1/auth/profile
//
//	@Summary	Actualizar nombre y email del usuario autenticado
//	@Description	Actualiza el nombre y email del usuario autenticado. Valida que el email no esté en uso.
//	@Tags		auth
//	@Accept		json
//	@Produce	json
//	@Security	CookieAuth
//	@Param		payload	body		UpdateProfilePayload	true	"Datos a actualizar"
//	@Success	200		{object}	map[string]interface{}	"data: User"
//	@Failure	400		{object}	map[string]string		"error de validación"
//	@Failure	409		{object}	map[string]string		"email ya en uso"
//	@Failure	401		{object}	map[string]string		"no autorizado"
//	@Router		/api/v1/auth/profile [put]
func (h *Handler) UpdateProfile(c *gin.Context) {
	userID, _ := c.Get("userID")
	var payload UpdateProfilePayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": validation.Translate(err)})
		return
	}
	ctx := c.Request.Context()
	updated, err := h.userRepo.Update(ctx, userID.(string), user.UpdateUserPayload{
		Name:  payload.Name,
		Email: payload.Email,
	})
	if errors.Is(err, user.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}
	if errors.Is(err, user.ErrEmailTaken) {
		c.JSON(http.StatusConflict, gin.H{"error": "email already in use"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update profile"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": updated})
}

// ChangePassword handles PUT /api/v1/auth/password
//
//	@Summary	Cambiar la contraseña del usuario autenticado
//	@Description	Cambia la contraseña del usuario autenticado. Requiere la contraseña actual y revoca las sesiones activas.
//	@Tags		auth
//	@Accept		json
//	@Produce	json
//	@Security	CookieAuth
//	@Param		payload	body		ChangePasswordPayload	true	"Datos de cambio de contraseña"
//	@Success	200	{object}	map[string]string		"message: password updated"
//	@Failure	400	{object}	map[string]string		"error de validación o proveedor incorrecto"
//	@Failure	401	{object}	map[string]string		"no autorizado o contraseña actual incorrecta"
//	@Router		/api/v1/auth/password [put]
func (h *Handler) ChangePassword(c *gin.Context) {
	userID, _ := c.Get("userID")
	email, _ := c.Get("email")
	var payload ChangePasswordPayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": validation.Translate(err)})
		return
	}
	if payload.NewPassword != payload.ConfirmPassword {
		c.JSON(http.StatusBadRequest, gin.H{"error": "new password and confirmation do not match"})
		return
	}
	ctx := c.Request.Context()
	currentHash, err := h.userRepo.GetPasswordByEmail(ctx, email.(string))
	if errors.Is(err, user.ErrWrongProvider) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "password change is not available for accounts using external login providers"})
		return
	}
	if errors.Is(err, user.ErrNotFound) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to change password"})
		return
	}
	if err := bcrypt.CompareHashAndPassword([]byte(currentHash), []byte(payload.CurrentPassword)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "current password is incorrect"})
		return
	}
	if err := bcrypt.CompareHashAndPassword([]byte(currentHash), []byte(payload.NewPassword)); err == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "new password must be different from the current password"})
		return
	}
	newHash, err := bcrypt.GenerateFromPassword([]byte(payload.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to change password"})
		return
	}
	if err := h.userRepo.UpdatePassword(ctx, userID.(string), string(newHash)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to change password"})
		return
	}
	if err := h.refreshRepo.RevokeAllForUser(ctx, userID.(string), time.Now().UTC()); err != nil {
		log.Print("failed to revoke refresh tokens after password change")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to revoke sessions"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "password updated successfully"})
}

func (h *Handler) issueTokensAndRespond(c *gin.Context, u models.User) {
	access, refresh, err := issueTokenPair(c.Request.Context(), h.cfg, h.refreshRepo, u, "")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
		return
	}
	setAuthCookies(c, access, refresh, isSecureRequest(c, h.cfg))
	c.JSON(http.StatusOK, gin.H{
		"data":       u,
		"expires_in": int(time.Now().Add(accessTokenTTL).Unix()),
	})
}
