package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
)

const apiContentSecurityPolicy = "default-src 'none'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'"

// SecurityHeaders adds baseline security headers to every API response.
// Swagger UI relies on inline scripts and styles, so it is excluded from the
// strict Content-Security-Policy while keeping the other headers.
func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")

		if !isSwaggerPath(c.Request.URL.Path) {
			c.Header("Content-Security-Policy", apiContentSecurityPolicy)
		}

		c.Next()
	}
}

func isSwaggerPath(path string) bool {
	return path == "/swagger" || strings.HasPrefix(path, "/swagger/")
}
