package weight

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/my-pets/api/internal/validation"
)

// Handler contiene las dependencias HTTP del historial de peso.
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

// ListByPet maneja GET /api/v1/pets/:id/weights
//
//	@Summary	Listar historial de peso de una mascota
//	@Description	Devuelve las mediciones de peso de una mascota ordenadas cronológicamente.
//	@Tags		weights
//	@Produce	json
//	@Security	CookieAuth
//	@Param		id	path		string					true	"ID de la mascota"
//	@Success	200	{object}	map[string]interface{}	"data: []WeightEntry"
//	@Failure	400	{object}	map[string]string		"id inválido"
//	@Failure	401	{object}	map[string]string		"autenticación requerida"
//	@Failure	404	{object}	map[string]string		"mascota no encontrada"
//	@Failure	500	{object}	map[string]string		"mensaje de error"
//	@Router		/api/v1/pets/{id}/weights [get]
func (h *Handler) ListByPet(c *gin.Context) {
	petID := c.Param("id")
	if petID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id inválido"})
		return
	}
	entries, err := h.repo.ListByPet(c.Request.Context(), petID, ownerID(c))
	if errors.Is(err, ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "mascota no encontrada"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error al obtener historial de peso"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": entries})
}

// Create maneja POST /api/v1/pets/:id/weights
//
//	@Summary	Registrar una medición de peso
//	@Description	Registra una medición de peso y actualiza el peso actual de la mascota.
//	@Tags		weights
//	@Accept		json
//	@Produce	json
//	@Security	CookieAuth
//	@Param		id		path		string			true	"ID de la mascota"
//	@Param		weight	body		CreatePayload	true	"Datos de la medición"
//	@Success	201		{object}	map[string]interface{}	"data: WeightEntry"
//	@Failure	400		{object}	map[string]string		"error de validación"
//	@Failure	401		{object}	map[string]string		"autenticación requerida"
//	@Failure	404		{object}	map[string]string		"mascota no encontrada"
//	@Failure	500		{object}	map[string]string		"mensaje de error"
//	@Router		/api/v1/pets/{id}/weights [post]
func (h *Handler) Create(c *gin.Context) {
	petID := c.Param("id")
	if petID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id inválido"})
		return
	}
	var payload CreatePayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": validation.Translate(err)})
		return
	}
	entry, err := h.repo.Create(c.Request.Context(), petID, ownerID(c), payload)
	if errors.Is(err, ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "mascota no encontrada"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error al registrar peso"})
		return
	}
	c.Header("Location", "/api/v1/weights/"+entry.ID)
	c.JSON(http.StatusCreated, gin.H{"data": entry})
}

// Update maneja PUT /api/v1/weights/:id
//
//	@Summary	Actualizar una medición de peso
//	@Description	Actualiza una medición de peso existente.
//	@Tags		weights
//	@Accept		json
//	@Produce	json
//	@Security	CookieAuth
//	@Param		id		path		string			true	"ID de la medición"
//	@Param		weight	body		UpdatePayload	true	"Datos de la medición"
//	@Success	200		{object}	map[string]interface{}	"data: WeightEntry"
//	@Failure	400		{object}	map[string]string		"error de validación"
//	@Failure	401		{object}	map[string]string		"autenticación requerida"
//	@Failure	404		{object}	map[string]string		"medición no encontrada"
//	@Failure	500		{object}	map[string]string		"mensaje de error"
//	@Router		/api/v1/weights/{id} [put]
func (h *Handler) Update(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id inválido"})
		return
	}
	var payload UpdatePayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": validation.Translate(err)})
		return
	}
	entry, err := h.repo.Update(c.Request.Context(), id, ownerID(c), payload)
	if errors.Is(err, ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "medición no encontrada"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error al actualizar peso"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": entry})
}

// Delete maneja DELETE /api/v1/weights/:id
//
//	@Summary	Eliminar una medición de peso
//	@Description	Elimina una medición de peso y recalcula el peso actual de la mascota.
//	@Tags		weights
//	@Produce	json
//	@Security	CookieAuth
//	@Param		id	path		string					true	"ID de la medición"
//	@Success	200	{object}	map[string]string		"mensaje de confirmación"
//	@Failure	401	{object}	map[string]string		"autenticación requerida"
//	@Failure	404	{object}	map[string]string		"medición no encontrada"
//	@Failure	500	{object}	map[string]string		"mensaje de error"
//	@Router		/api/v1/weights/{id} [delete]
func (h *Handler) Delete(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id inválido"})
		return
	}
	err := h.repo.Delete(c.Request.Context(), id, ownerID(c))
	if errors.Is(err, ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "medición no encontrada"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error al eliminar peso"})
		return
	}
	c.Status(http.StatusNoContent)
}
