package activity

import "github.com/gin-gonic/gin"

// RegisterRoutes monta los endpoints del feed de actividad.
func RegisterRoutes(rg *gin.RouterGroup, h *Handler) {
	group := rg.Group("/activity")
	{
		group.GET("", h.List)
	}
}
