package activity

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// Handler contiene las dependencias HTTP del feed de actividad.
type Handler struct {
	repo Repository
}

// NewHandler construye un Handler con el repositorio dado.
func NewHandler(repo Repository) *Handler {
	return &Handler{repo: repo}
}

func ownerID(c *gin.Context) string {
	return c.GetString("userID")
}

var allowedTypes = map[string]bool{
	"pet":                 true,
	"weight":              true,
	"health_record":       true,
	"vaccine_application": true,
	"exam":                true,
	"medication_log":      true,
	"care_log":            true,
	"expense":             true,
	"appointment":         true,
}

// List maneja GET /api/v1/activity
//
//	@Summary	Feed de actividad
//	@Description	Devuelve una línea de tiempo paginada de la actividad del usuario y sus mascotas.
//	@Tags		activity
//	@Produce	json
//	@Security	CookieAuth
//	@Param		page		query		int						false	"Número de página (por defecto 1)"
//	@Param		per_page	query		int						false	"Elementos por página (por defecto 10)"
//	@Param		pet_id		query		string					false	"Filtrar por mascota"
//	@Param		type		query		string					false	"Filtrar por tipo de evento"
//	@Success	200			{object}	ActivityReport
//	@Failure	400			{object}	map[string]string		"parámetros inválidos"
//	@Failure	401			{object}	map[string]string		"autenticación requerida"
//	@Router		/api/v1/activity [get]
func (h *Handler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	perPage, _ := strconv.Atoi(c.DefaultQuery("per_page", "10"))
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 10
	}
	if perPage > 100 {
		perPage = 100
	}
	activityType := c.Query("type")
	if activityType != "" && !allowedTypes[activityType] {
		c.JSON(http.StatusBadRequest, gin.H{"error": "tipo de actividad inválido"})
		return
	}
	report, err := h.repo.List(c.Request.Context(), ownerID(c), c.Query("pet_id"), activityType, page, perPage)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error al obtener actividad"})
		return
	}
	c.JSON(http.StatusOK, report)
}
