package auth

import (
	"bytes"
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/my-pets/api/internal/config"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestIsSecureRequest(t *testing.T) {
	tests := []struct {
		name       string
		appURL     string
		tls        bool
		cloudFront string
		forwarded  string
		want       bool
	}{
		{name: "http local", appURL: "http://localhost:8080", want: false},
		{name: "https directo", appURL: "http://localhost:8080", tls: true, want: true},
		{name: "CloudFront https", cloudFront: "https", want: true},
		{name: "CloudFront http", cloudFront: "http", want: false},
		{name: "X-Forwarded-Proto https", forwarded: "https", want: true},
		{name: "X-Forwarded-Proto lista", forwarded: "https, http", want: true},
		{name: "X-Forwarded-Proto http con APP_URL https", appURL: "https://d123.cloudfront.net", forwarded: "http", want: true},
		{name: "APP_URL https fallback", appURL: "https://d123.cloudfront.net", want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, _ := setupGin()
			if tt.tls {
				c.Request.TLS = &tls.ConnectionState{}
			}
			if tt.cloudFront != "" {
				c.Request.Header.Set("CloudFront-Forwarded-Proto", tt.cloudFront)
			}
			if tt.forwarded != "" {
				c.Request.Header.Set("X-Forwarded-Proto", tt.forwarded)
			}

			cfg := &config.Config{AppURL: tt.appURL}
			require.Equal(t, tt.want, isSecureRequest(c, cfg))
		})
	}
}

func TestLogin_SecureCookieBehindCloudFront(t *testing.T) {
	m := new(mockUserRepo)
	handler := NewHandler(testConfig(), m, newFakeRefreshRepo())

	pwdHash := hashPassword(t, "password123")
	m.On("GetPasswordByEmail", mock.Anything, "test@test.com").Return(pwdHash, nil)
	m.On("GetByEmail", mock.Anything, "test@test.com").Return(defaultUser, nil)

	c, w := setupGin()
	c.Request = httptest.NewRequest("POST", "/api/v1/auth/login",
		bytes.NewBufferString(`{"email":"test@test.com","password":"password123"}`))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Request.Header.Set("CloudFront-Forwarded-Proto", "https")

	handler.Login(c)

	require.Equal(t, http.StatusOK, w.Code)
	for _, cookie := range w.Result().Cookies() {
		if cookie.Name == "access_token" || cookie.Name == "refresh_token" {
			require.True(t, cookie.Secure, "cookie %s debe ser Secure", cookie.Name)
			require.True(t, cookie.HttpOnly, "cookie %s debe ser HttpOnly", cookie.Name)
		}
	}
	m.AssertExpectations(t)
}

func TestLogout_SecureCookieBehindCloudFront(t *testing.T) {
	m := new(mockUserRepo)
	handler := NewHandler(testConfig(), m, newFakeRefreshRepo())

	c, w := setupGin()
	c.Request = httptest.NewRequest("POST", "/api/v1/auth/logout", nil)
	c.Request.Header.Set("CloudFront-Forwarded-Proto", "https")

	handler.Logout(c)

	require.Equal(t, http.StatusOK, w.Code)
	for _, cookie := range w.Result().Cookies() {
		if cookie.Name == "access_token" || cookie.Name == "refresh_token" {
			require.True(t, cookie.Secure, "cookie %s debe ser Secure al limpiarse", cookie.Name)
		}
	}
	m.AssertExpectations(t)
}
