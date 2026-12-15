package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type rateVisitor struct {
	count int
	reset time.Time
}

// RateLimit aplica un límite simple en memoria por IP y ventana fija.
func RateLimit(limit int, window time.Duration) gin.HandlerFunc {
	var mu sync.Mutex
	visitors := make(map[string]*rateVisitor)

	return func(c *gin.Context) {
		now := time.Now()
		key := c.ClientIP()
		mu.Lock()
		v := visitors[key]
		if v == nil || now.After(v.reset) {
			v = &rateVisitor{reset: now.Add(window)}
			visitors[key] = v
		}
		v.count++
		allowed := v.count <= limit
		mu.Unlock()
		if !allowed {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "too many requests"})
			return
		}
		c.Next()
	}
}
