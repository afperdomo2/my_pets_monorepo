package appointment

import "github.com/gin-gonic/gin"

// RegisterRoutes monta los endpoints de citas veterinarias.
func RegisterRoutes(rg *gin.RouterGroup, h *Handler) {
	appointments := rg.Group("/appointments")
	{
		appointments.GET("", h.List)
		appointments.POST("", h.Create)
		appointments.GET("/upcoming", h.Upcoming)
		appointments.PUT("/:id", h.Update)
		appointments.PATCH("/:id/status", h.UpdateStatus)
		appointments.DELETE("/:id", h.Delete)
	}
}
