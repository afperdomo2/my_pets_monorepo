package report

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// Handler agrupa las dependencias para los handlers HTTP de report.
type Handler struct {
	repo Repository
}

// NewHandler construye un Handler con el repositorio dado.
func NewHandler(repo Repository) *Handler {
	return &Handler{repo: repo}
}

// ownerID extrae el ID del usuario autenticado del contexto Gin (seteado por el middleware JWT).
func ownerID(c *gin.Context) string {
	return c.GetString("userID")
}

// GetCoverage maneja GET /api/v1/reports/coverage
// Calcula la cobertura preventiva de todas las mascotas del usuario autenticado.
//
//	@Summary	Obtener cobertura preventiva
//	@Description	Calcula la cobertura del esquema obligatorio de vacunas y desparasitaciones para las mascotas del usuario autenticado.
//	@Tags		report
//	@Produce	json
//	@Security	CookieAuth
//	@Success	200	{object}	map[string]interface{}	"data: CoverageReport"
//	@Failure	401	{object}	map[string]string		"autenticación requerida"
//	@Failure	500	{object}	map[string]string		"mensaje de error"
//	@Router		/api/v1/reports/coverage [get]
func (h *Handler) GetCoverage(c *gin.Context) {
	coverage, err := h.repo.GetCoverage(c.Request.Context(), ownerID(c), time.Now().UTC())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error al obtener cobertura preventiva"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": coverage})
}

// GetPetHealthReport maneja GET /api/v1/reports/pets/:pet_id
// Devuelve el informe de salud completo de una mascota del usuario autenticado.
//
//	@Summary	Obtener informe de salud de una mascota
//	@Description	Devuelve datos de la mascota, cobertura preventiva, registros de salud con aplicaciones y exámenes con resultados.
//	@Tags		report
//	@Produce	json
//	@Security	CookieAuth
//	@Param		pet_id	path		string					true	"ID de la mascota"
//	@Success	200		{object}	map[string]interface{}	"data: PetHealthReport"
//	@Failure	400		{object}	map[string]string		"pet_id inválido"
//	@Failure	401		{object}	map[string]string		"autenticación requerida"
//	@Failure	404		{object}	map[string]string		"mascota no encontrada o no pertenece al usuario"
//	@Failure	500		{object}	map[string]string		"mensaje de error"
//	@Router		/api/v1/reports/pets/{pet_id} [get]
func (h *Handler) GetPetHealthReport(c *gin.Context) {
	petID := c.Param("pet_id")
	if petID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "pet_id inválido"})
		return
	}

	petReport, err := h.repo.GetPetHealthReport(c.Request.Context(), petID, ownerID(c), time.Now().UTC())
	if errors.Is(err, ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "mascota no encontrada o no pertenece al usuario"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error al obtener informe de salud"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": petReport})
}
