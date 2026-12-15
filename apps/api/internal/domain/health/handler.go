package health

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const readinessTimeout = 2 * time.Second

// Handler returns a simple liveness response.
//
//	@Summary	Verificación de salud del servicio
//	@Description	Endpoint de verificación de salud (liveness) del servicio.
//	@Tags		health
//	@Produce	json
//	@Success	200	{object}	map[string]string	"ok"
//	@Router		/health [get]
func Handler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"service": "my-pets-api",
	})
}

// Ready returns the readiness handler. It verifies database connectivity with
// a lightweight SELECT 1 query before reporting the service as ready.
//
//	@Summary	Verificación de disponibilidad del servicio
//	@Description	Endpoint de readiness: comprueba la conexión a la base de datos con SELECT 1.
//	@Tags		health
//	@Produce	json
//	@Success	200	{object}	map[string]string	"ok"
//	@Failure	503	{object}	map[string]string	"servicio no disponible"
//	@Router		/ready [get]
func Ready(db *gorm.DB) gin.HandlerFunc {
	return readinessHandler(func(ctx context.Context) error {
		return db.WithContext(ctx).Exec("SELECT 1").Error
	})
}

type readinessCheck func(context.Context) error

func readinessHandler(check readinessCheck) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), readinessTimeout)
		defer cancel()

		if err := check(ctx); err != nil {
			log.Printf("readiness check failed: %v", err)
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"status":  "unavailable",
				"service": "my-pets-api",
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"service": "my-pets-api",
		})
	}
}
