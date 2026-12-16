package middleware

import (
	"context"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// RequestIDHeader is the HTTP header used to propagate the request ID.
const RequestIDHeader = "X-Request-ID"

const (
	requestIDGinKey    = "requestID"
	maxRequestIDLength = 128
)

type requestIDContextKey struct{}

// RequestID accepts an incoming X-Request-ID header when valid (printable
// ASCII, up to 128 characters) or generates a UUID v4 otherwise. The resolved
// ID is echoed in the response header, stored in the Gin context under
// "requestID" and attached to the request context.
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := strings.TrimSpace(c.GetHeader(RequestIDHeader))
		if !isValidRequestID(requestID) {
			requestID = uuid.NewString()
		}

		c.Set(requestIDGinKey, requestID)
		c.Header(RequestIDHeader, requestID)
		c.Request = c.Request.WithContext(
			context.WithValue(c.Request.Context(), requestIDContextKey{}, requestID),
		)
		c.Next()
	}
}

// RequestIDFromContext returns the request ID stored in ctx, or "" if absent.
func RequestIDFromContext(ctx context.Context) string {
	requestID, _ := ctx.Value(requestIDContextKey{}).(string)
	return requestID
}

func isValidRequestID(requestID string) bool {
	if requestID == "" || len(requestID) > maxRequestIDLength {
		return false
	}
	for i := 0; i < len(requestID); i++ {
		if requestID[i] < 0x21 || requestID[i] > 0x7e {
			return false
		}
	}
	return true
}
