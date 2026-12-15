package report

import "github.com/gin-gonic/gin"

// RegisterRoutes monta los endpoints de report sobre el RouterGroup recibido.
//
// Rutas bajo /reports:
//   - GET /reports/coverage           → cobertura preventiva de las mascotas del usuario
//   - GET /reports/pets/:pet_id       → informe de salud completo de una mascota
func RegisterRoutes(rg *gin.RouterGroup, h *Handler) {
	reports := rg.Group("/reports")
	{
		reports.GET("/coverage", h.GetCoverage)
		reports.GET("/pets/:pet_id", h.GetPetHealthReport)
	}
}
