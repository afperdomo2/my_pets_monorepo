package care

import "github.com/gin-gonic/gin"

// RegisterRoutes monta los endpoints de rutina diaria.
//
// Rutas:
//   - GET    /care-tasks            → listar tareas (filtros pet_id, active)
//   - POST   /care-tasks            → crear tarea
//   - GET    /care-tasks/today      → tareas del día con estado
//   - PUT    /care-tasks/:id        → actualizar tarea
//   - DELETE /care-tasks/:id        → eliminar tarea
//   - GET    /care-logs             → historial de cumplimiento
//   - POST   /care-logs             → registrar tarea hecha u omitida
//   - DELETE /care-logs/:id         → deshacer registro
func RegisterRoutes(rg *gin.RouterGroup, h *Handler) {
	tasks := rg.Group("/care-tasks")
	{
		tasks.GET("", h.ListTasks)
		tasks.POST("", h.CreateTask)
		tasks.GET("/today", h.Today)
		tasks.PUT("/:id", h.UpdateTask)
		tasks.DELETE("/:id", h.DeleteTask)
	}
	logs := rg.Group("/care-logs")
	{
		logs.GET("", h.ListLogs)
		logs.POST("", h.CreateLog)
		logs.DELETE("/:id", h.DeleteLog)
	}
}
