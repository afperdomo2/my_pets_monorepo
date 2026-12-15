package middleware

import (
	"bytes"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type idempotencyEntry struct {
	status  int
	body    []byte
	expires time.Time
}

type capturingWriter struct {
	gin.ResponseWriter
	buf    bytes.Buffer
	status int
}

func (w *capturingWriter) Write(data []byte) (int, error) {
	w.buf.Write(data)
	return w.ResponseWriter.Write(data)
}

func (w *capturingWriter) WriteHeader(code int) {
	if w.status == 0 {
		w.status = code
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *capturingWriter) Status() int {
	if w.status == 0 {
		return w.ResponseWriter.Status()
	}
	return w.status
}

// Idempotency reutiliza la respuesta de un POST si llega la misma clave
// Idempotency-Key dentro de la ventana de retención.
func Idempotency(ttl time.Duration) gin.HandlerFunc {
	var mu sync.Mutex
	entries := make(map[string]idempotencyEntry)

	return func(c *gin.Context) {
		if c.Request.Method != http.MethodPost {
			c.Next()
			return
		}
		key := c.GetHeader("Idempotency-Key")
		if key == "" {
			c.Next()
			return
		}
		now := time.Now()
		mu.Lock()
		if entry, ok := entries[key]; ok && now.Before(entry.expires) {
			mu.Unlock()
			c.Data(entry.status, "application/json; charset=utf-8", entry.body)
			c.Abort()
			return
		}
		mu.Unlock()

		orig := c.Writer
		cw := &capturingWriter{ResponseWriter: orig}
		c.Writer = cw
		c.Next()
		status := cw.Status()
		if status < 500 && status != http.StatusNoContent {
			mu.Lock()
			entries[key] = idempotencyEntry{status: status, body: append([]byte(nil), cw.buf.Bytes()...), expires: now.Add(ttl)}
			mu.Unlock()
		}
	}
}
