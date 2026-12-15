package weight

import "github.com/gin-gonic/gin"

// RegisterRoutes monta los endpoints del historial de peso.
//
// Rutas:
//   - GET    /pets/:id/weights  → listar mediciones de una mascota
//   - POST   /pets/:id/weights  → registrar medición
//   - PUT    /weights/:id       → actualizar medición
//   - DELETE /weights/:id       → eliminar medición
func RegisterRoutes(rg *gin.RouterGroup, h *Handler) {
	pets := rg.Group("/pets")
	{
		pets.GET("/:id/weights", h.ListByPet)
		pets.POST("/:id/weights", h.Create)
	}
	weights := rg.Group("/weights")
	{
		weights.PUT("/:id", h.Update)
		weights.DELETE("/:id", h.Delete)
	}
}
