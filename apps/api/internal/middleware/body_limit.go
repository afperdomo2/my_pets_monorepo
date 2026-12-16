package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// DefaultMaxBodyBytes es el límite por defecto para el cuerpo de una petición (1 MiB).
const DefaultMaxBodyBytes int64 = 1 << 20

// BodyLimit rechaza peticiones cuyo Content-Length supere maxBytes y limita
// lecturas adicionales con http.MaxBytesReader para cubrir bodies chunked.
func BodyLimit(maxBytes int64) gin.HandlerFunc {
	if maxBytes <= 0 {
		maxBytes = DefaultMaxBodyBytes
	}

	return func(c *gin.Context) {
		if c.Request.ContentLength > maxBytes {
			c.AbortWithStatusJSON(http.StatusRequestEntityTooLarge, gin.H{"error": "request body too large"})
			return
		}
		if c.Request.Body != nil {
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes)
		}
		c.Next()
	}
}
