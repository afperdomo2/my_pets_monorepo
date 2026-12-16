package expense

import "github.com/gin-gonic/gin"

// RegisterRoutes monta los endpoints de gastos.
func RegisterRoutes(rg *gin.RouterGroup, h *Handler) {
	expenses := rg.Group("/expenses")
	{
		expenses.GET("", h.List)
		expenses.POST("", h.Create)
		expenses.GET("/summary", h.Summary)
		expenses.PUT("/:id", h.Update)
		expenses.DELETE("/:id", h.Delete)
	}
}
