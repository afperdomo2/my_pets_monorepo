package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestRequestID_GeneratesUUIDWhenMissing(t *testing.T) {
	w, ctxID, ginID := performRequestIDMiddleware(t, "")

	require.Equal(t, http.StatusOK, w.Code)
	generated := w.Header().Get(RequestIDHeader)
	require.NotEmpty(t, generated)
	_, err := uuid.Parse(generated)
	require.NoError(t, err)
	require.Equal(t, generated, ctxID)
	require.Equal(t, generated, ginID)
}

func TestRequestID_PreservesValidIncomingHeader(t *testing.T) {
	const incoming = "req-abc_123:xyz.456"

	w, ctxID, ginID := performRequestIDMiddleware(t, incoming)

	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, incoming, w.Header().Get(RequestIDHeader))
	require.Equal(t, incoming, ctxID)
	require.Equal(t, incoming, ginID)
}

func TestRequestID_ReplacesInvalidIncomingHeader(t *testing.T) {
	invalidIDs := []struct {
		name  string
		value string
	}{
		{name: "too long", value: strings.Repeat("a", maxRequestIDLength+1)},
		{name: "contains space", value: "not a valid id"},
		{name: "non printable", value: "bad\x01id"},
	}

	for _, tt := range invalidIDs {
		t.Run(tt.name, func(t *testing.T) {
			w, ctxID, ginID := performRequestIDMiddleware(t, tt.value)

			require.Equal(t, http.StatusOK, w.Code)
			generated := w.Header().Get(RequestIDHeader)
			require.NotEqual(t, tt.value, generated)
			_, err := uuid.Parse(generated)
			require.NoError(t, err)
			require.Equal(t, generated, ctxID)
			require.Equal(t, generated, ginID)
		})
	}
}

func performRequestIDMiddleware(t *testing.T, incoming string) (*httptest.ResponseRecorder, string, string) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	var ctxID, ginID string
	r := gin.New()
	r.Use(RequestID())
	r.GET("/test", func(c *gin.Context) {
		ctxID = RequestIDFromContext(c.Request.Context())
		ginID = c.GetString("requestID")
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	if incoming != "" {
		req.Header.Set(RequestIDHeader, incoming)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w, ctxID, ginID
}
