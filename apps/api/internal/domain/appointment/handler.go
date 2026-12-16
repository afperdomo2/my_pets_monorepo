package appointment

import (
	"errors"
	"math"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/my-pets/api/internal/validation"
)

// Handler contiene las dependencias HTTP de citas.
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

// List maneja GET /api/v1/appointments
//
//	@Summary	Listar citas veterinarias
//	@Description	Lista las citas del usuario autenticado con filtros de alcance y paginación.
//	@Tags		appointments
//	@Produce	json
//	@Security	CookieAuth
//	@Param		page		query		int						false	"Número de página"
//	@Param		per_page	query		int						false	"Elementos por página"
//	@Param		pet_id		query		string					false	"ID de mascota"
//	@Param		scope		query		string					false	"upcoming, past o vacío"
//	@Success	200			{object}	map[string]interface{}	"data, total, page, per_page, total_pages"
//	@Failure	400			{object}	map[string]string		"parámetro inválido"
//	@Router		/api/v1/appointments [get]
func (h *Handler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	perPage, _ := strconv.Atoi(c.DefaultQuery("per_page", "10"))
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 10
	}
	scope := c.Query("scope")
	if scope != "" && scope != "upcoming" && scope != "past" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "scope inválido"})
		return
	}
	items, total, err := h.repo.List(c.Request.Context(), ownerID(c), c.Query("pet_id"), scope, page, perPage)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error al obtener citas"})
		return
	}
	totalPages := int(math.Ceil(float64(total) / float64(perPage)))
	c.JSON(http.StatusOK, gin.H{
		"data": items, "total": total, "page": page, "per_page": perPage, "total_pages": totalPages,
	})
}

// Upcoming maneja GET /api/v1/appointments/upcoming
//
//	@Summary	Próximas citas
//	@Description	Devuelve las próximas citas programadas del usuario.
//	@Tags		appointments
//	@Produce	json
//	@Security	CookieAuth
//	@Param		limit	query		int						false	"Cantidad máxima (por defecto 5)"
//	@Success	200		{object}	map[string]interface{}	"data: []Appointment"
//	@Router		/api/v1/appointments/upcoming [get]
func (h *Handler) Upcoming(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "5"))
	items, err := h.repo.Upcoming(c.Request.Context(), ownerID(c), time.Now().UTC(), limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error al obtener próximas citas"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}

// Create maneja POST /api/v1/appointments
//
//	@Summary	Crear cita veterinaria
//	@Description	Registra una nueva cita para una mascota.
//	@Tags		appointments
//	@Accept		json
//	@Produce	json
//	@Security	CookieAuth
//	@Param		appointment	body		CreatePayload			true	"Datos de la cita"
//	@Success	201			{object}	map[string]interface{}	"data: Appointment"
//	@Failure	400			{object}	map[string]string		"error de validación"
//	@Failure	404			{object}	map[string]string		"mascota no encontrada"
//	@Router		/api/v1/appointments [post]
func (h *Handler) Create(c *gin.Context) {
	var payload CreatePayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": validation.Translate(err)})
		return
	}
	item, err := h.repo.Create(c.Request.Context(), ownerID(c), payload)
	if errors.Is(err, ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "mascota no encontrada"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error al crear cita"})
		return
	}
	c.Header("Location", "/api/v1/appointments/"+item.ID)
	c.JSON(http.StatusCreated, gin.H{"data": item})
}

// Update maneja PUT /api/v1/appointments/:id
//
//	@Summary	Actualizar cita veterinaria
//	@Description	Actualiza una cita existente.
//	@Tags		appointments
//	@Accept		json
//	@Produce	json
//	@Security	CookieAuth
//	@Param		id			path		string					true	"ID de la cita"
//	@Param		appointment	body		UpdatePayload			true	"Datos actualizados"
//	@Success	200			{object}	map[string]interface{}	"data: Appointment"
//	@Failure	404			{object}	map[string]string		"no encontrada"
//	@Router		/api/v1/appointments/{id} [put]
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
	item, err := h.repo.Update(c.Request.Context(), id, ownerID(c), payload)
	if errors.Is(err, ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "cita no encontrada"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error al actualizar cita"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": item})
}

// UpdateStatus maneja PATCH /api/v1/appointments/:id/status
//
//	@Summary	Cambiar estado de cita
//	@Description	Marca una cita como programada, completada o cancelada.
//	@Tags		appointments
//	@Accept		json
//	@Produce	json
//	@Security	CookieAuth
//	@Param		id		path		string					true	"ID de la cita"
//	@Param		status	body		StatusPayload			true	"Nuevo estado"
//	@Success	200		{object}	map[string]interface{}	"data: Appointment"
//	@Failure	404		{object}	map[string]string		"no encontrada"
//	@Router		/api/v1/appointments/{id}/status [patch]
func (h *Handler) UpdateStatus(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id inválido"})
		return
	}
	var payload StatusPayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": validation.Translate(err)})
		return
	}
	item, err := h.repo.UpdateStatus(c.Request.Context(), id, ownerID(c), payload.Status)
	if errors.Is(err, ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "cita no encontrada"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error al actualizar estado de cita"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": item})
}

// Delete maneja DELETE /api/v1/appointments/:id
//
//	@Summary	Eliminar cita
//	@Description	Elimina una cita veterinaria.
//	@Tags		appointments
//	@Produce	json
//	@Security	CookieAuth
//	@Param		id	path		string					true	"ID de la cita"
//	@Success	200	{object}	map[string]string		"mensaje de confirmación"
//	@Failure	404	{object}	map[string]string		"no encontrada"
//	@Router		/api/v1/appointments/{id} [delete]
func (h *Handler) Delete(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id inválido"})
		return
	}
	err := h.repo.Delete(c.Request.Context(), id, ownerID(c))
	if errors.Is(err, ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "cita no encontrada"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error al eliminar cita"})
		return
	}
	c.Status(http.StatusNoContent)
}
