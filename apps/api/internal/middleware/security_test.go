package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestSecurityHeaders_SetsSecurityHeaders(t *testing.T) {
	w := performSecurityHeadersRequest(t, http.MethodGet, "/api/v1/pets")

	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, "nosniff", w.Header().Get("X-Content-Type-Options"))
	require.Equal(t, "DENY", w.Header().Get("X-Frame-Options"))
	require.Equal(t, "strict-origin-when-cross-origin", w.Header().Get("Referrer-Policy"))
	require.Equal(t, apiContentSecurityPolicy, w.Header().Get("Content-Security-Policy"))
}

func TestSecurityHeaders_OmitsCSPForSwagger(t *testing.T) {
	for _, path := range []string{"/swagger", "/swagger/index.html", "/swagger/doc.json"} {
		w := performSecurityHeadersRequest(t, http.MethodGet, path)

		require.Equal(t, "nosniff", w.Header().Get("X-Content-Type-Options"), path)
		require.Equal(t, "DENY", w.Header().Get("X-Frame-Options"), path)
		require.Equal(t, "strict-origin-when-cross-origin", w.Header().Get("Referrer-Policy"), path)
		require.Empty(t, w.Header().Get("Content-Security-Policy"), path)
	}
}

func TestSecurityHeaders_AppliesToErrorResponses(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(SecurityHeaders())

	req := httptest.NewRequest(http.MethodGet, "/api/v1/unknown", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusNotFound, w.Code)
	require.Equal(t, "nosniff", w.Header().Get("X-Content-Type-Options"))
	require.Equal(t, "DENY", w.Header().Get("X-Frame-Options"))
	require.Equal(t, apiContentSecurityPolicy, w.Header().Get("Content-Security-Policy"))
}

func performSecurityHeadersRequest(t *testing.T, method, path string) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(SecurityHeaders())
	r.Any("/api/*path", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	r.Any("/swagger", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	r.Any("/swagger/*any", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(method, path, nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}
