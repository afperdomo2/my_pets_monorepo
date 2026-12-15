package medication

import "github.com/gin-gonic/gin"

// RegisterRoutes monta los endpoints de medicamentos.
//
// Rutas:
//   - GET    /medications                  → listar medicamentos (filtros pet_id, status)
//   - POST   /medications                  → crear medicamento
//   - GET    /medications/today            → tomas programadas y medicamentos a demanda del día
//   - GET    /medications/:id              → obtener medicamento
//   - PUT    /medications/:id              → actualizar medicamento
//   - PATCH  /medications/:id/status       → pausar / reanudar / finalizar
//   - DELETE /medications/:id              → eliminar medicamento
//   - GET    /medications/:id/logs         → historial de tomas
//   - POST   /medications/:id/logs         → registrar toma administrada u omitida
//   - DELETE /medication-logs/:id          → deshacer registro de toma
func RegisterRoutes(rg *gin.RouterGroup, h *Handler) {
	meds := rg.Group("/medications")
	{
		meds.GET("", h.List)
		meds.POST("", h.Create)
		meds.GET("/today", h.Today)
		meds.GET("/:id", h.GetByID)
		meds.PUT("/:id", h.Update)
		meds.PATCH("/:id/status", h.UpdateStatus)
		meds.DELETE("/:id", h.Delete)
		meds.GET("/:id/logs", h.ListLogs)
		meds.POST("/:id/logs", h.CreateLog)
	}
	logs := rg.Group("/medication-logs")
	{
		logs.DELETE("/:id", h.DeleteLog)
	}
}
